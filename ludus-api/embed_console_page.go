package ludusapi

import (
	"embed"
)

// consolePage 是嵌入的console_page目录，用于提供嵌入式文件系统。
//go:embed console_page
var consolePage embed.FS
