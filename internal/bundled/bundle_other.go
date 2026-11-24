//go:build !windows || !amd64

package bundled

import (
	"errors"
)

func Path(string) (string, error) {
	return "", errors.New("当前仅 Windows amd64 版本内置 Mihomo，请设置自定义内核路径")
}
