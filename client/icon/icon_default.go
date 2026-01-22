//go:build !windows

package icon

import (
	_ "embed"
)

//go:embed icon.png
var iconData []byte

func GetIcon() []byte {
	return iconData
}
