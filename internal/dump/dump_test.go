package dump

import (
	"bytes"
	"strings"
	"testing"
)

func run(t *testing.T, in []byte, opt Options) string {
	t.Helper()
	var out bytes.Buffer
	if err := Dump(bytes.NewReader(in), &out, opt); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestBasic(t *testing.T) {
	got := run(t, []byte("ABC"), Default())
	if !strings.HasPrefix(got, "00000000  ") {
		t.Fatalf("偏移前缀不对: %q", got)
	}
	if !strings.Contains(got, "41 42 43") {
		t.Fatalf("十六进制不对: %q", got)
	}
	if !strings.Contains(got, "|ABC|") {
		t.Fatalf("ASCII 侧栏不对: %q", got)
	}
}

func TestEmpty(t *testing.T) {
	if got := run(t, nil, Default()); got != "" {
		t.Fatalf("空输入应输出空: %q", got)
	}
}

// 不可打印字符要显示成点，不能原样输出把终端搞乱
func TestNonPrintable(t *testing.T) {
	got := run(t, []byte{0x00, 0x1f, 0x7f, 0xff, 'A'}, Default())
	if !strings.Contains(got, "|....A|") {
		t.Fatalf("不可打印字符应显示为点: %q", got)
	}
}

// 最后一行不满时，ASCII 栏必须仍然对齐
func TestPartialLineAlignment(t *testing.T) {
	full := run(t, bytes.Repeat([]byte("A"), 16), Default())
	part := run(t, []byte("AB"), Default())

	fullBar := strings.Index(full, "|")
	partBar := strings.Index(part, "|")
	if fullBar != partBar {
		t.Fatalf("不满一行时 ASCII 栏没对齐: 满行 %d 列，半行 %d 列", fullBar, partBar)
	}
}

func TestWidth(t *testing.T) {
	got := run(t, []byte("ABCDEFGH"), Options{Width: 4})
	lines := strings.Split(strings.TrimRight(got, "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("8 字节按宽度 4 应为 2 行，实际 %d 行: %q", len(lines), got)
	}
	if !strings.HasPrefix(lines[1], "00000004") {
		t.Fatalf("第二行偏移应为 4: %q", lines[1])
	}
}

func TestOffset(t *testing.T) {
	got := run(t, []byte("A"), Options{Width: 16, Offset: 0x100})
	if !strings.HasPrefix(got, "00000100") {
		t.Fatalf("起始偏移没生效: %q", got)
	}
}

func TestUpper(t *testing.T) {
	got := run(t, []byte{0xab}, Options{Width: 16, Upper: true})
	if !strings.Contains(got, "AB") {
		t.Fatalf("大写没生效: %q", got)
	}
}

func TestNoASCII(t *testing.T) {
	got := run(t, []byte("ABC"), Options{Width: 16, NoASCII: true})
	if strings.Contains(got, "|") {
		t.Fatalf("关掉 ASCII 栏后不该有竖线: %q", got)
	}
}

func TestGroupSpacing(t *testing.T) {
	// 分组为 4 时，第 4 个字节前面应该多一个空格
	got := run(t, bytes.Repeat([]byte{0x41}, 8), Options{Width: 8, Group: 4})
	if !strings.Contains(got, "41 41 41 41  41") {
		t.Fatalf("分组空格不对: %q", got)
	}
}

// 分组为 0 表示不分组，不能除零崩掉
func TestGroupZero(t *testing.T) {
	got := run(t, []byte("AB"), Options{Width: 16, Group: 0})
	if !strings.Contains(got, "41 42") {
		t.Fatalf("不分组时输出不对: %q", got)
	}
}

func TestNegativeGroupRejected(t *testing.T) {
	var out bytes.Buffer
	if err := Dump(bytes.NewReader([]byte("A")), &out, Options{Width: 16, Group: -1}); err == nil {
		t.Fatal("负数分组应该报错")
	}
}

// 宽度非法时退回默认值而不是崩
func TestZeroWidthFallsBack(t *testing.T) {
	got := run(t, []byte("A"), Options{Width: 0})
	if got == "" {
		t.Fatal("宽度为 0 应退回默认宽度")
	}
}

// 多行数据的偏移必须连续递增
func TestMultiLineOffsets(t *testing.T) {
	got := run(t, bytes.Repeat([]byte("X"), 40), Options{Width: 16})
	lines := strings.Split(strings.TrimRight(got, "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("40 字节应为 3 行，实际 %d", len(lines))
	}
	wants := []string{"00000000", "00000010", "00000020"}
	for i, w := range wants {
		if !strings.HasPrefix(lines[i], w) {
			t.Errorf("第 %d 行偏移应为 %s: %q", i+1, w, lines[i])
		}
	}
}
