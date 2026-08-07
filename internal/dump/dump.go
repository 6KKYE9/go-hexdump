package dump

import (
	"bufio"
	"fmt"
	"io"
)

// Options 控制输出样式。
type Options struct {
	Width   int   // 每行几个字节
	Offset  int64 // 起始偏移，显示用
	Group   int   // 每几个字节空一格
	NoASCII bool  // 不显示右边的 ASCII 侧栏
	Upper   bool  // 十六进制用大写
}

func Default() Options {
	return Options{Width: 16, Group: 8}
}

// Dump 读字节流，按 hexdump 的样子输出。
func Dump(r io.Reader, w io.Writer, opt Options) error {
	if opt.Width <= 0 {
		opt.Width = 16
	}
	if opt.Group < 0 {
		return fmt.Errorf("分组大小不能为负")
	}

	hexFmt := "%02x"
	if opt.Upper {
		hexFmt = "%02X"
	}

	br := bufio.NewReader(r)
	bw := bufio.NewWriter(w)
	defer bw.Flush()

	buf := make([]byte, opt.Width)
	off := opt.Offset

	for {
		n, err := io.ReadFull(br, buf)
		if n == 0 {
			if err == io.EOF || err == io.ErrUnexpectedEOF {
				return nil
			}
			if err != nil {
				return err
			}
		}

		if e := writeLine(bw, buf[:n], off, opt, hexFmt); e != nil {
			return e
		}
		off += int64(n)

		// ReadFull 读不满就是到头了
		if err == io.EOF || err == io.ErrUnexpectedEOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

func writeLine(w *bufio.Writer, data []byte, off int64, opt Options, hexFmt string) error {
	if _, err := fmt.Fprintf(w, "%08x  ", off); err != nil {
		return err
	}

	for i := 0; i < opt.Width; i++ {
		if opt.Group > 0 && i > 0 && i%opt.Group == 0 {
			w.WriteByte(' ')
		}
		if i < len(data) {
			fmt.Fprintf(w, hexFmt+" ", data[i])
		} else {
			// 最后一行不满也要补空格，右边 ASCII 栏才对得齐
			w.WriteString("   ")
		}
	}

	if !opt.NoASCII {
		w.WriteString(" |")
		for _, b := range data {
			w.WriteByte(printable(b))
		}
		w.WriteByte('|')
	}
	return w.WriteByte('\n')
}

// printable 不可打印的字节统一显示成点，否则控制字符会把终端搞乱。
func printable(b byte) byte {
	if b >= 0x20 && b < 0x7f {
		return b
	}
	return '.'
}
