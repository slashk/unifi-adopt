package cmd /* Copyright © 2022 Ken Pepple <ken@pepple.io> */

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var cfgFile string
var configErr error
var debug bool
var pushoverMessage bool
var WAP []string
var UNAME, CERTFILE, INFORMURL, WAPLIST, PUSHOVER_APP_TOKEN, PUSHOVER_USER_KEY string

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "unifi-adopt",
	Short: "Monitor your Ubiqiti WAPs to ensure that stay connected to your Unifi server",
	Long: `Monitor your Ubiqiti WAPs to ensure that stay connected to your Unifi server.
This tool will read a config file (defaults to ~/.unifi-adopt) and query each WAP configured
by SSHing to it and set the inform-url to your configuration.`,
	Run: func(cmd *cobra.Command, args []string) {
		if debug {
			printConfigs()
		}
		if configErr != nil {
			fmt.Fprintln(os.Stderr, "cannot read config file:", configErr)
			os.Exit(1)
		}
		// TODO fixme
		w, err := parseWAP(WAPLIST)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		_, err = os.Open(CERTFILE)
		if err != nil {
			fmt.Fprintf(os.Stderr, "SSH certificates unusable: %v", err)
		}
		if INFORMURL == "" {
			fmt.Fprintln(os.Stderr, "INFORMURL is not configured")
			os.Exit(1)
		}
		if !checkWAPs(w) {
			os.Exit(1)
		}
	},
}

// checkWAPs checks each WAP and sets the inform URL on those not connected to it.
// A WAP that fails is reported and skipped; the result is false if any failed.
func checkWAPs(waps []string) bool {
	ok := true
	for _, wap := range waps {
		connected, err := checkConnected(wap, UNAME, CERTFILE, INFORMURL)
		if err != nil {
			ok = false
			fmt.Printf("%s cannot be checked: %v\n", wap, err)
			notify(fmt.Sprintf("%s cannot be contacted", wap))
			continue
		}
		if connected {
			continue
		}
		fmt.Printf("%s is not connected to %s\n", wap, INFORMURL)
		if _, err := setInform(wap, UNAME, CERTFILE, INFORMURL); err != nil {
			ok = false
			fmt.Printf("%s cannot be configured: %v\n", wap, err)
			notify(fmt.Sprintf("%s cannot be configured", wap))
			continue
		}
		fmt.Printf("%s set to informed URL\n", wap)
		notify(fmt.Sprintf("%s inform URL set", wap))
	}
	return ok
}

// notify sends a pushover message if they are enabled
func notify(message string) {
	if pushoverMessage && checkPushoverKeys(PUSHOVER_USER_KEY, PUSHOVER_APP_TOKEN) {
		sendPush(message, PUSHOVER_USER_KEY, PUSHOVER_APP_TOKEN)
	}
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.

	rootCmd.PersistentFlags().StringVarP(&cfgFile, "config", "c", "$HOME/.unifi-adopt", "config file")
	rootCmd.PersistentFlags().BoolVarP(&debug, "debug", "d", false, "debug to see all network calls")
	rootCmd.PersistentFlags().BoolVarP(&pushoverMessage, "pushover", "p", false, "send pushover messages on all actions")

	// Cobra also supports local flags, which will only run
	// when this action is called directly.
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

// initConfig reads in config file and ENV variables if set.
func initConfig() {
	path := expandHome(cfgFile)
	if debug {
		fmt.Printf("\nUsing config file: %s\n", path)
	}
	if path != "" {
		viper.SetConfigFile(path)
		viper.SetConfigType(configType(path))
	} else {
		// Search the home and current directories for ".unifi-adopt" with a known extension.
		home, err := os.UserHomeDir()
		cobra.CheckErr(err)
		viper.AddConfigPath(home)
		viper.AddConfigPath(".")
		viper.SetConfigName(".unifi-adopt")
	}

	// viper.AutomaticEnv() // read in environment variables that match

	// If a config file is found, read it in.
	// Failures are reported by the root command, as others don't need the config.
	configErr = viper.ReadInConfig()
	if configErr != nil {
		if debug {
			fmt.Println("Error reading in viper config file")
			fmt.Println(configErr)
			viper.Debug()
		}
	}
	WAPLIST = viper.GetString("WAPLIST")
	UNAME = viper.GetString("USERNAME")
	INFORMURL = viper.GetString("INFORMURL")
	CERTFILE = viper.GetString("CERTFILE")
	PUSHOVER_APP_TOKEN = viper.GetString("PUSHOVER_APP_TOKEN")
	PUSHOVER_USER_KEY = viper.GetString("PUSHOVER_USER_KEY")
	if pushoverMessage && !checkPushoverKeys(PUSHOVER_USER_KEY, PUSHOVER_APP_TOKEN) {
		fmt.Fprintln(os.Stderr, "No usable pushover keys found. Please create them in ~/.unifi-adopt config file.")
		os.Exit(1)
	}
	if debug {
		viper.Debug()
		fmt.Println("end config setting")
	}
}

// expandHome replaces a leading $HOME, as in the default config path, with the
// user's home directory.
func expandHome(path string) string {
	if rest, ok := strings.CutPrefix(path, "$HOME/"); ok {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, rest)
		}
	}
	return path
}

// configType returns the config format for path from its extension. Files without
// a known extension, such as the default .unifi-adopt, are KEY=value files.
func configType(path string) string {
	ext := strings.TrimPrefix(filepath.Ext(path), ".")
	if slices.Contains(viper.SupportedExts, ext) {
		return ext
	}
	return "env"
}

func printConfigs() {
	fmt.Printf("WAPS: %v\nUSERNAME: %v\nINFORMURL: %v\nCERTFILE: %v\n", WAPLIST, UNAME, INFORMURL, CERTFILE)
}
