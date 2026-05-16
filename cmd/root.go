/*
Copyright © 2026 CHITANO KUMAR <chitnaokumar@gmail.com>
*/
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var inputFilePath string
var outputFilePath string

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "goku",
	Short: "JSON/YAML convertar.",
	Long:  `JSON/YAML Converter is a lightweight and efficient command-line application built with the Go programming language. The tool is designed to help developers, DevOps engineers, students, and system administrators quickly convert JSON data into clean, human-readable YAML format with speed and reliability.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if inputFilePath == "" && outputFilePath == "" {
			return cmd.Help()
		}

		if inputFilePath == "" || outputFilePath == "" {
			return fmt.Errorf("both input and output file paths are required")
		}

		return convertFile(inputFilePath, outputFilePath)
	},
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
	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.

	// rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.goku.yaml)")

	rootCmd.Flags().StringVarP(&inputFilePath, "input", "i", "", "Input file path (.json, .yaml, .yml)")
	rootCmd.Flags().StringVarP(&outputFilePath, "output", "o", "", "Output file path (.json, .yaml, .yml)")
}
