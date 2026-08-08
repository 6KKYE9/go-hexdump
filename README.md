# go-hexdump

又在终端里为个编码解码去开浏览器搜网页？别了，一行命令的事。

十六进制查看文件，带 ASCII 侧栏。零依赖。

## 装

```
go build -o go-hexdump .
```

## 用

```
go-hexdump data.bin
go-hexdump -w 8 -g 4 data.bin           # 每行 8 字节，每 4 个空一格
go-hexdump -skip 512 -n 128 disk.img    # 从 512 字节处读 128 字节
go-hexdump -u data.bin                  # 十六进制大写
go-hexdump -no-ascii data.bin           # 只要十六进制
cat file | go-hexdump                   # 管道
```

输出长这样：

```
00000000  48 65 6c 6c 6f 2c 20 77  6f 72 6c 64 21 0a        |Hello, world!.|
```

## 选项

| 选项 | 说明 |
|---|---|
| `-w N` | 每行几个字节，默认 16 |
| `-g N` | 每几个字节空一格，默认 8，给 0 就不分组 |
| `-skip N` | 跳过开头 N 个字节，显示的偏移会跟着调整 |
| `-n N` | 最多读 N 个字节 |
| `-u` | 十六进制用大写 |
| `-no-ascii` | 不显示右边的 ASCII 侧栏 |

## 说明

- 最后一行不满时会补空格，ASCII 侧栏仍然对齐。
- 不可打印的字节在侧栏显示成 `.`，免得控制字符把终端搞乱。
- `-skip` 会同步调整显示的偏移，看到的位置就是文件里的真实位置。
