/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os/exec"

	"github.com/spf13/cobra"
)

// proto2pbCmd represents the proto2pb command
var proto2pbCmd = &cobra.Command{
	Use:   "proto2pb",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {
		exec.Command(
			"protoc",
			"-I", ".",
			" --go_out=./"+Address,
			"--go-grpc_out=./"+File,
			"./proto.proto",
		).Run()
		fmt.Println("proto2pb called")
	},
}
var (
	Address string
	File    string
)

func init() {
	rootCmd.AddCommand(proto2pbCmd)
	proto2pbCmd.Flags().StringVarP(&Address, "add", "p", "", "")
	proto2pbCmd.Flags().StringVarP(&File, "file", "o", "", "")
	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// proto2pbCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// proto2pbCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
