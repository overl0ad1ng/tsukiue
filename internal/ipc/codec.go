package ipc

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

const (
	// MaxMessageSize 是单条 NDJSON 消息允许的最大字节数（含行尾分隔符）。
	MaxMessageSize = 1024 * 1024 // 1 MiB

	initialBufferSize = 4 * 1024 // 4 KiB，按需自动扩容至 MaxMessageSize
)

// ErrMessageTooLarge 表示单条 NDJSON 消息超过 MaxMessageSize 限制。
var ErrMessageTooLarge = errors.New("ipc message too large")

// Codec 提供基于 NDJSON（每行一条完整 JSON 消息）的 IPC 消息编解码能力。
// 读（Decode）和写（Encode）互不共享状态，可分别在独立 goroutine 中并发调用；
// 但多个 goroutine 并发调用同一方向的方法时需要外部同步。
type Codec struct {
	scanner *bufio.Scanner
	w       io.Writer
}

// NewCodec 创建一个使用 NDJSON 格式的 IPC 消息编解码器。
func NewCodec(r io.Reader, w io.Writer) *Codec {
	var scanner *bufio.Scanner
	if r != nil {
		scanner = bufio.NewScanner(r)
		scanner.Buffer(make([]byte, initialBufferSize), MaxMessageSize)
	}

	return &Codec{
		scanner: scanner,
		w:       w,
	}
}

// Encode 将 v 序列化为单行紧凑 JSON 并追加换行符后写入输出流。
// 若单条消息（含行尾换行符）超过 MaxMessageSize，会返回包装了 ErrMessageTooLarge 的错误且不写入任何字节。
func (c *Codec) Encode(v any) error {
	if c == nil || c.w == nil {
		return errors.New("codec writer is not initialized")
	}

	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("encode message: %w", err)
	}

	if len(data)+1 > MaxMessageSize {
		return fmt.Errorf("%w (%d > %d bytes)", ErrMessageTooLarge, len(data)+1, MaxMessageSize)
	}

	data = append(data, '\n')
	n, err := c.w.Write(data)
	if err != nil {
		return fmt.Errorf("write message: %w", err)
	}

	if n != len(data) {
		return fmt.Errorf("write message: %w", io.ErrShortWrite)
	}

	return nil
}

// Decode 从输入流读取一行完整的 JSON 消息并反序列化到 v。
// 当输入流正常结束时返回 io.EOF；单条消息超过 MaxMessageSize 时返回包装了 ErrMessageTooLarge 与 bufio.ErrTooLong 的错误。
func (c *Codec) Decode(v any) error {
	if c == nil || c.scanner == nil {
		return errors.New("codec reader is not initialized")
	}

	if !c.scanner.Scan() {
		if err := c.scanner.Err(); err != nil {
			if errors.Is(err, bufio.ErrTooLong) {
				return fmt.Errorf("%w (limit: %d bytes): %w", ErrMessageTooLarge, MaxMessageSize, err)
			}
			return fmt.Errorf("read message: %w", err)
		}

		return io.EOF
	}

	if err := json.Unmarshal(c.scanner.Bytes(), v); err != nil {
		return fmt.Errorf("decode message: %w", err)
	}

	return nil
}
