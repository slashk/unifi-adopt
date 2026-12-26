package cmd /* Copyright © 2022 Ken Pepple <ken@pepple.io> */

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/spf13/viper"
	"golang.org/x/crypto/ssh"
)

const testInfo = `Model:       UAP-AC-Pro-Gen2
Version:     6.2.44.14098
MAC Address: 74:83:c2:b0:73:45
IP Address:  10.0.1.63
Hostname:    ac-pro-1
Uptime:      1733214 seconds
Status:      %s
`

// fakeWAP is an SSH server that answers the info command with status and
// records the set-inform commands it receives.
type fakeWAP struct {
	status     string
	informExit uint32 // exit status of set-inform
	mu         sync.Mutex
	inform     []string
}

func (f *fakeWAP) informs() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.inform...)
}

// startWAP serves a fakeWAP on 127.0.0.1 and points the package config at it.
func startWAP(t *testing.T, status string) *fakeWAP {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(key)
	if err != nil {
		t.Fatal(err)
	}
	keyFile := filepath.Join(t.TempDir(), "id_rsa")
	block := &pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)}
	if err := os.WriteFile(keyFile, pem.EncodeToMemory(block), 0600); err != nil {
		t.Fatal(err)
	}
	config := &ssh.ServerConfig{
		PublicKeyCallback: func(ssh.ConnMetadata, ssh.PublicKey) (*ssh.Permissions, error) { return nil, nil },
	}
	config.AddHostKey(signer)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	oldPort, oldUser, oldCert, oldInform := sshPort, UNAME, CERTFILE, INFORMURL
	t.Cleanup(func() {
		l.Close()
		sshPort, UNAME, CERTFILE, INFORMURL = oldPort, oldUser, oldCert, oldInform
	})
	_, sshPort, _ = net.SplitHostPort(l.Addr().String())
	UNAME, CERTFILE, INFORMURL = "admin", keyFile, "192.0.2.10:8080"

	f := &fakeWAP{status: status}
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			go f.serve(conn, config)
		}
	}()
	return f
}

func (f *fakeWAP) serve(conn net.Conn, config *ssh.ServerConfig) {
	_, chans, reqs, err := ssh.NewServerConn(conn, config)
	if err != nil {
		return
	}
	go ssh.DiscardRequests(reqs)
	for newChannel := range chans {
		ch, requests, err := newChannel.Accept()
		if err != nil {
			return
		}
		for req := range requests {
			if req.Type != "exec" {
				req.Reply(false, nil)
				continue
			}
			var exec struct{ Command string }
			ssh.Unmarshal(req.Payload, &exec)
			req.Reply(true, nil)
			var exit uint32
			if strings.Contains(exec.Command, "set-inform") {
				exit = f.informExit
				f.mu.Lock()
				f.inform = append(f.inform, exec.Command)
				f.mu.Unlock()
			} else {
				fmt.Fprintf(ch, testInfo, f.status)
			}
			ch.SendRequest("exit-status", false, ssh.Marshal(struct{ Status uint32 }{exit}))
			ch.Close()
		}
	}
}

func TestCheckWAPsConnected(t *testing.T) {
	f := startWAP(t, "Connected (http://192.0.2.10:8080/inform)")
	if !checkWAPs([]string{"127.0.0.1"}) {
		t.Error("expected success")
	}
	if got := f.informs(); len(got) != 0 {
		t.Errorf("connected WAP was changed: %q", got)
	}
}

func TestCheckWAPsSetsInform(t *testing.T) {
	for _, status := range []string{"Isolated", "Connected (http://10.0.3.202:30002/inform)"} {
		t.Run(status, func(t *testing.T) {
			f := startWAP(t, status)
			if !checkWAPs([]string{"127.0.0.1"}) {
				t.Error("expected success")
			}
			got := f.informs()
			if len(got) != 1 || strings.TrimSpace(got[0]) != "mca-cli-op set-inform http://192.0.2.10:8080/inform" {
				t.Errorf("unexpected set-inform commands: %q", got)
			}
		})
	}
}

func TestCheckWAPsContinuesAfterFailure(t *testing.T) {
	f := startWAP(t, "Isolated")
	// the first address is not a valid host, so it cannot be dialed
	if checkWAPs([]string{"not a host", "127.0.0.1"}) {
		t.Error("expected failure to be reported")
	}
	if got := f.informs(); len(got) != 1 {
		t.Errorf("second WAP was not configured: %q", got)
	}
}

func TestCheckWAPsSetInformFails(t *testing.T) {
	f := startWAP(t, "Isolated")
	f.informExit = 1
	if checkWAPs([]string{"127.0.0.1"}) {
		t.Error("expected the failed set-inform to be reported")
	}
	if got := f.informs(); len(got) != 1 {
		t.Errorf("unexpected set-inform commands: %q", got)
	}
}

func TestSetInformDialError(t *testing.T) {
	if ok, err := setInform("127.0.0.1", "admin", filepath.Join(t.TempDir(), "missing"), "192.0.2.10:8080"); ok || err == nil {
		t.Errorf("expected an error, got %v, %v", ok, err)
	}
}

func TestInitConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home) // Windows
	write := func(name, content string) {
		if err := os.WriteFile(filepath.Join(home, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(".unifi-adopt", "WAPLIST=default\nINFORMURL=192.0.2.10:8080\n")
	write("test.env", "WAPLIST=env\n")
	write("test.yaml", "WAPLIST: yaml\n")

	oldFile, oldErr, oldList, oldInform := cfgFile, configErr, WAPLIST, INFORMURL
	t.Cleanup(func() {
		viper.Reset()
		cfgFile, configErr, WAPLIST, INFORMURL = oldFile, oldErr, oldList, oldInform
	})
	for file, want := range map[string]string{
		rootCmd.PersistentFlags().Lookup("config").DefValue: "default",
		filepath.Join(home, "test.env"):                     "env",
		filepath.Join(home, "test.yaml"):                    "yaml",
	} {
		viper.Reset()
		cfgFile = file
		initConfig()
		if configErr != nil || WAPLIST != want {
			t.Errorf("%s: WAPLIST = %q, error %v; want %q", file, WAPLIST, configErr, want)
		}
	}

	// an empty -c searches the home directory for a known extension
	write(".unifi-adopt.yaml", "WAPLIST: search\n")
	viper.Reset()
	cfgFile = ""
	initConfig()
	if configErr != nil || WAPLIST != "search" {
		t.Errorf("search: WAPLIST = %q, error %v", WAPLIST, configErr)
	}

	viper.Reset()
	cfgFile = filepath.Join(home, "missing.env")
	initConfig()
	if configErr == nil {
		t.Error("expected an error for a missing config file")
	}
}
