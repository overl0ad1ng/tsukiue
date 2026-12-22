package address

import (
	"fmt"
	"net/netip"
	"strings"
	"unicode"
)

// 解析目标地址，转换成 user 和 host
func ParseTarget(address string) (user string, host string, err error) {
	before, after, found := strings.Cut(address, "@")

	if !found {
		err = fmt.Errorf("invalid address: %s", address)
		return
	}

	// 是否为空
	if before == "" || after == "" {
		err = fmt.Errorf("user or host must not be empty")
		return
	}

	// 空白字符为非法字符
	if strings.ContainsFunc(before, unicode.IsSpace) || strings.ContainsFunc(after, unicode.IsSpace) {
		err = fmt.Errorf("user or host must not contain whitespace")
		return
	}

	// host 里面不允许再出现 @
	if strings.Contains(after, "@") {
		err = fmt.Errorf("address must contain exactly one '@'")
		return
	}

	if _, errAddr := netip.ParseAddr(after); errAddr != nil {
		// 合法 ip 直接通过 否则按 hostname 校验
		// 避免 999.999.999.999 这类非法 ip 被当成域名漏过
		if errHostname := validateHostname(after); errHostname != nil {
			err = errHostname
			return
		}
	}

	return before, after, nil
}
