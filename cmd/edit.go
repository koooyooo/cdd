/*
Copyright © 2023 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"runtime"

	"github.com/koooyooo/cdd/common"
	"github.com/spf13/cobra"
)

// editCmd represents the edit command
var editCmd = &cobra.Command{
	Use:     "edit",
	Short:   "edit .cdd.yaml directly",
	Long:    ``,
	Example: `$ cdd edit`,
	Run: func(cmd *cobra.Command, args []string) {
		c, err := editCommand(runtime.GOOS)
		if err != nil {
			log.Fatal(err)
		}
		c.Stdin = os.Stdin
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		if err := c.Run(); err != nil {
			log.Fatal(err)
		}
	},
}

func editCommand(goos string) (*exec.Cmd, error) {
	path, err := common.CDDPath()
	if err != nil {
		return nil, err
	}
	switch goos {
	case "darwin", "linux", "freebsd":
		return exec.Command("vim", path), nil
	case "windows":
		return exec.Command("notepad.exe", path), nil
	default:
		return nil, fmt.Errorf("unsupported os: %s", goos)
	}
}

func init() {
	rootCmd.AddCommand(editCmd)
}
