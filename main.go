package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"go-hexdump/internal/dump"
)

func main() {
	opt := dump.Default()
	skip := flag.Int64("skip", 0, "跳过开头多少字节")
	limit := flag.Int64("n", 0, "最多读多少字节，0 为不限")
	flag.IntVar(&opt.Width, "w", 16, "每行几个字节")
	flag.IntVar(&opt.Group, "g", 8, "每几个字节空一格，0 为不分组")
	flag.BoolVar(&opt.NoASCII, "no-ascii", false, "不显示右边的 ASCII 侧栏")
	flag.BoolVar(&opt.Upper, "u", false, "十六进制用大写")
	flag.Usage = usage
	flag.Parse()

	var r io.Reader = os.Stdin
	if args := flag.Args(); len(args) > 0 {
		f, err := os.Open(args[0])
		if err != nil {
			fmt.Fprintln(os.Stderr, "打不开文件:", err)
			os.Exit(1)
		}
		defer f.Close()
		r = f
	}

	if *skip > 0 {
		if _, err := io.CopyN(io.Discard, r, *skip); err != nil && err != io.EOF {
			fmt.Fprintln(os.Stderr, "跳过失败:", err)
			os.Exit(1)
		}
		// 偏移要跟着跳，不然显示的位置对不上原文件
		opt.Offset = *skip
	}
	if *limit > 0 {
		r = io.LimitReader(r, *limit)
	}

	if err := dump.Dump(r, os.Stdout, opt); err != nil {
		fmt.Fprintln(os.Stderr, "处理失败:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `go-hexdump — 十六进制查看文件

用法:
  go-hexdump [选项] [文件]        不给文件就读标准输入

选项:
  -w N         每行几个字节，默认 16
  -g N         每几个字节空一格，默认 8，0 为不分组
  -skip N      跳过开头 N 个字节
  -n N         最多读 N 个字节
  -u           十六进制用大写
  -no-ascii    不显示右边的 ASCII 侧栏

例子:
  go-hexdump data.bin
  go-hexdump -w 8 -g 4 data.bin
  go-hexdump -skip 512 -n 128 disk.img
  cat file | go-hexdump -u
`)
}
