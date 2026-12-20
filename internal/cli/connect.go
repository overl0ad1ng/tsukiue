package cli

import (
	"flag"
	"fmt"
	tsukiuessh "tsukiue/internal/ssh"
)

func Connect(args []string) error {
	argCmd := flag.NewFlagSet("connect", flag.ContinueOnError)

	portPtr := argCmd.Int("port", 22, "ssh connection port")
	localPortPtr := argCmd.Int("local-port", 3000, "")
	remotePortPtr := argCmd.Int("remote-port", 3000, "")
	identityPtr := argCmd.String("identity", "", "ssh private key path")

	if parseErr := argCmd.Parse(args); parseErr != nil {
		return parseErr
	}

	// 处理 port 端口
	port := *portPtr

	if err := validatePort(port); err != nil {
		return err
	}

	// 校验主机名
	if argCmd.NArg() != 1 {
		return fmt.Errorf("expected 1 arguments, got %v", argCmd.NArg())
	}

	targetAddress := argCmd.Arg(0)

	user, host, addressErr := parseAddress(targetAddress)

	if addressErr != nil {
		return addressErr
	}

	client, err := tsukiuessh.CreateClient(*identityPtr, user, host, port)

	if err != nil {
		return fmt.Errorf("SSH connection failed: %w", err)
	}

	defer client.Close()

	fmt.Println("SSH connection established successfully")

	session, err := client.NewSession()

	if err != nil {
		return fmt.Errorf("failed to create a new session: %w", err)
	}

	defer session.Close()

	output, err := session.CombinedOutput("whoami")

	if err != nil {
		return fmt.Errorf("failed to run commands in the session: %w", err)
	}

	fmt.Println(string(output))

	tsukiuessh.StartLocalTunnel(client, *localPortPtr, *remotePortPtr)

	return nil
}
