package ssh

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

func CreateClient(path, user, host string, port int) (*ssh.Client, error) {
	authMethod, err := loadPrivateKey(path)

	if err != nil {
		return nil, err
	}

	hostKeyCallback, err := loadKnownHosts()

	if err != nil {
		return nil, err
	}

	config := &ssh.ClientConfig{
		User:            user,
		Auth:            []ssh.AuthMethod{authMethod},
		HostKeyCallback: hostKeyCallback,
		// TODO: 根据 known_hosts 动态选择 Host Key 算法，
		// 避免硬编码 ED25519 导致其他服务器无法连接。
		HostKeyAlgorithms: []string{ssh.KeyAlgoED25519},
		Timeout:           10 * time.Second,
	}

	portStr := strconv.Itoa(port)
	address := net.JoinHostPort(host, portStr)

	return ssh.Dial("tcp", address, config)
}

func loadKnownHosts() (ssh.HostKeyCallback, error) {
	homeDir, err := os.UserHomeDir()

	if err != nil {
		return nil, fmt.Errorf("failed to read home dir: %w", err)
	}

	knownhostsFile := filepath.Join(homeDir, ".ssh", "known_hosts")

	callback, err := knownhosts.New(knownhostsFile)

	if err != nil {
		return nil, fmt.Errorf("failed to create a host key callback: %w", err)
	}

	return callback, nil
}

func loadPrivateKey(path string) (ssh.AuthMethod, error) {
	privateKeyBytes, err := os.ReadFile(path)

	if err != nil {
		return nil, fmt.Errorf("failed to read private key: %w", err)
	}

	signer, err := ssh.ParsePrivateKey(privateKeyBytes)

	if err != nil {
		return nil, fmt.Errorf("failed to parse private key: %w", err)
	}

	return ssh.PublicKeys(signer), nil
}
