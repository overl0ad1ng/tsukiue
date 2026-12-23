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

	return dialWithTimeout(address, config)
}

// 处理 ssh.Dial 的超时问题，ssh 并不存在 DialTimeout 函数，
// 所以需要手动处理。handshake 和 TCP connection 采用共用的
func dialWithTimeout(address string, config *ssh.ClientConfig) (*ssh.Client, error) {
	if config.Timeout < 0 {
		return nil, fmt.Errorf("invalid ssh connection timeout")
	}

	timeout := config.Timeout
	if config.Timeout == 0 {
		timeout = 10 * time.Second
	}

	deadline := time.Now().Add(timeout)

	// 通过 net.Dialer 创建一个存在 Deadline 的建立器
	d := net.Dialer{
		Deadline: deadline,
	}

	conn, err := d.Dial("tcp", address)
	if err != nil {
		return nil, err
	}

	// conn.SetDeadline 并不一定创建成功，例如连接已经关闭等等
	if err := conn.SetDeadline(deadline); err != nil {
		conn.Close()
		return nil, err
	}

	c, chans, reqs, err := ssh.NewClientConn(conn, address, config)
	if err != nil {
		conn.Close() // 这里其实不用再关闭一次，如果建立失败 ssh.NewClientConn 自己会关闭
		return nil, err
	}

	// 握手完成后清除 deadline，防止影响后续正常的隧道读写
	if err := conn.SetDeadline(time.Time{}); err != nil {
		// 这里只用关闭 NewClientConn 返回的新 conn `c`，
		// 这个新 conn 已经接管了 d.Dial 的 conn，关闭它同样也会关闭原有的 d.Dial -> conn
		c.Close()
		return nil, err
	}

	return ssh.NewClient(c, chans, reqs), nil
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
