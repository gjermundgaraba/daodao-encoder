package main

import (
	fmt "fmt"
	"os"

	"github.com/gjermundgaraba/daodao-encoder/migrate"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: daodao-encoder <command>")
		os.Exit(1)
	}
	command := os.Args[1]
	switch command {
	case "encode-wrapped-migrate-msg":
		if len(os.Args) < 6 {
			fmt.Println("Usage: daodao-encoder encode-wrapped-migrate-msg <signer> <client-id> <new-checksum> <base64-migrate-msg>")
			os.Exit(1)
		}
		wrappedMigrateMsg, err := migrate.EncodeWrappedMigrateMsg(os.Args[2], os.Args[3], os.Args[4], os.Args[5])
		if err != nil {
			fmt.Println("Error encoding wrapped migrate message:", err)
			os.Exit(1)
		}

		fmt.Println("--------------------------------")
		fmt.Println("Wrapped migrate message:", wrappedMigrateMsg)
	case "decode-wrapped-migrate-msg":
		if len(os.Args) < 3 {
			fmt.Println("Usage: daodao-encoder decode-wrapped-migrate-msg <base64-wrapped-migrate-msg>")
			os.Exit(1)
		}
		authzJSON, migrateContractJSON, migrateMsgJSON, err := migrate.DecodeWrappedMigrateMsg(os.Args[2])
		if err != nil {
			fmt.Println("Error decoding wrapped migrate message:", err)
			os.Exit(1)
		}

		fmt.Println("--------------------------------")
		fmt.Println("Authz JSON:", string(authzJSON))
		fmt.Println("Migrate Contract JSON:", string(migrateContractJSON))
		fmt.Println("Migrate Message JSON:", string(migrateMsgJSON))
	default:
		fmt.Println("Unknown command:", command)
		fmt.Println("Usage: daodao-encoder decode-wrapped-migrate-msg ...")
		os.Exit(1)
	}
}
