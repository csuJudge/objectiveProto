package objgrade

import (
	"strings"
	"testing"
)

// 规范用例表 · 四仓共用（本包为 Go 权威，pljp_frontend/src/utils/objectiveAnswers.js 为镜像）。
// 用例名、行序、期望值三样东西必须与前端镜像的规范用例表逐字一致。
// 要增删用例或改期望值，必须 Go 与前端同一批改动一起做。
type parityCase struct {
	name           string // 用例中文名，跨仓比对的凭据，不许改
	stored         string // 标准答案
	reply          string // 学生作答
	want           bool   // 期望判定结果
	normalizedJoin string // stored 经「拆分再拼接」后的规范化形态；已规范化的用例与 stored 相同
}

// parityCases 逐空判分规范用例表, 共 29 条(条数由 TestParityTableCaseCount 钉死)。
// 「标准答案缺失一律判错」由 标准答案缺失判错 / 标准答案缺失且未作答判错 / 标准答案纯空白判错 / 标准答案多空全空判错 四条守。
// 「数值等价」口径(2026-12 拍板)取代旧的「字符串比较非数值」：0.50 与 0.5 判对。
var parityCases = []parityCase{
	{"单空相同", "A", "A", true, "A"},
	{"单空不同", "A", "B", false, "A"},
	{"区分大小写", "a", "A", false, "a"},
	{"首尾空白忽略", "  A  ", "A", true, "A"},
	{"内部空格保留", "A B", "A  B", false, "A B"},
	{"多空完全相同", "A|||B|||C", "A|||B|||C", true, "A|||B|||C"},
	{"多空顺序敏感", "A|||B", "B|||A", false, "A|||B"},
	{"多空逐段去空白", " A ||| B ", "A|||B", true, "A|||B"},
	{"段数不等作答少一空", "A|||B", "A", false, "A|||B"},
	{"段数不等作答多一空", "A|||B", "A|||B|||", false, "A|||B"},
	{"空段保留且对齐", "A|||", "A|||", true, "A|||"},
	{"空段不等于缺段", "A|||", "A", false, "A|||"},
	{"数值等价尾零相等", "0.50|||1.0", "0.5|||1.0", true, "0.50|||1.0"},
	{"标准答案缺失判错", "", "A", false, ""},
	{"标准答案缺失且未作答判错", "", "", false, ""},
	{"未作答对真实答案", "A|||B", "", false, "A|||B"},
	{"单竖线不算分隔符", "A|B", "A|B", true, "A|B"},
	{"标准答案纯空白判错", "   ", "   ", false, ""},
	{"标准答案多空全空判错", "|||", "|||", false, "|||"},
	{"全角字母归一判对", "ＡＢ", "AB", true, "ＡＢ"},
	{"全角空格归一判对", "面向对象\u3000编程", "面向对象 编程", true, "面向对象\u3000编程"},
	{"全角标点归一判对", "有限，连续", "有限,连续", true, "有限，连续"},
	{"分号多备选命中", "运行时异常;Runtime Exception", "Runtime Exception", true, "运行时异常;Runtime Exception"},
	{"分号多备选未命中", "运行时异常;Runtime Exception", "编译时异常", false, "运行时异常;Runtime Exception"},
	{"全角分号作多备选分隔", "A；B", "B", true, "A；B"},
	{"多备选段去首尾空白", "A ; B", " B ", true, "A ; B"},
	{"数值等价符号前导零", "+007", "7", true, "+007"},
	{"数值不等判错", "0.5", "0.51", false, "0.5"},
	{"分数不支持数值比较", "1/2", "0.5", false, "1/2"},
}

// TestAnswersRightParityTable 规范用例表逐条钉住 AnswersRight 的判定行为
func TestAnswersRightParityTable(t *testing.T) {
	for _, c := range parityCases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			if got := AnswersRight(c.stored, c.reply); got != c.want {
				t.Fatalf("AnswersRight(%q, %q) = %v, 期望 %v", c.stored, c.reply, got, c.want)
			}
		})
	}
}

// TestAnswersRoundTripParity 拆分再拼接的往返一致性：
// stored 已是规范化形态时 JoinAnswers(SplitAnswers(x)) == x；
// 表里刻意带首尾空白的用例拼出的是各自的规范化形态。
func TestAnswersRoundTripParity(t *testing.T) {
	for _, c := range parityCases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			if got := JoinAnswers(SplitAnswers(c.stored)); got != c.normalizedJoin {
				t.Fatalf("JoinAnswers(SplitAnswers(%q)) = %q, 期望 %q", c.stored, got, c.normalizedJoin)
			}
		})
	}
}

// TestParityTableCaseCount 用例总条数钉死为 29: 与前端镜像的行数守卫对齐, 增删用例必须同批改
func TestParityTableCaseCount(t *testing.T) {
	const wantCases = 29
	if len(parityCases) != wantCases {
		t.Fatalf("规范用例表条数 = %d, 期望 %d(增删用例必须四仓同批改)", len(parityCases), wantCases)
	}
}

// TestSplitAndJoinBasics 拆分与拼接自身的约定：
// 空串也拆出一段(单空 legacy 数据就靠这条与整串相等判断对齐)，拼接空切片得到空串。
func TestSplitAndJoinBasics(t *testing.T) {
	if got := len(SplitAnswers("")); got != 1 {
		t.Fatalf("SplitAnswers(\"\") 段数 = %d, 期望 1", got)
	}
	if got := len(SplitAnswers("A|||B")); got != 2 {
		t.Fatalf("SplitAnswers(\"A|||B\") 段数 = %d, 期望 2", got)
	}
	if got := JoinAnswers(nil); got != "" {
		t.Fatalf("JoinAnswers(nil) = %q, 期望空串", got)
	}
	if got := JoinAnswers([]string{}); got != "" {
		t.Fatalf("JoinAnswers(空切片) = %q, 期望空串", got)
	}
	if got := SplitAnswers(" A ||| B "); len(got) != 2 || got[0] != "A" || got[1] != "B" {
		t.Fatalf("SplitAnswers 多空去空白 = %q, 期望 [A B]", got)
	}
	if got := SplitAnswers("|||A"); len(got) != 2 || got[0] != "" || got[1] != "A" {
		t.Fatalf("SplitAnswers 首段留空 = %q, 期望 [空 A]", got)
	}
	if got := SplitAnswers(strings.Repeat(Separator, 2)); len(got) != 3 || got[0] != "" || got[1] != "" || got[2] != "" {
		t.Fatalf("SplitAnswers 三段全空 = %q, 期望 [空空空]", got)
	}
	if got := JoinAnswers([]string{"A", ""}); got != "A|||" {
		t.Fatalf("JoinAnswers 留空段 = %q, 期望 A|||", got)
	}
	if got := JoinAnswers([]string{" A ", "B\t"}); got != "A|||B" {
		t.Fatalf("JoinAnswers 每段去空白 = %q, 期望 A|||B", got)
	}
}

// TestSegmentRightDetails 单空比较的补充细节：
// 多备选与精确相等共存、数值比较不吃单位与百分号、全角竖线不被误当分隔符。
func TestSegmentRightDetails(t *testing.T) {
	cases := []struct {
		name string
		s    string
		r    string
		want bool
	}{
		{"备选含精确相等", "A", "A", true},
		{"备选空段对齐", "", "", true},
		{"分号备选大小写敏感", "run;Run", "RUN", false},
		{"数值不吃百分号", "50%", "50", false},
		{"数值不吃千分位", "1,000", "1000", false},
		{"负小数等价", "-0.50", "-0.5", true},
		{"整数与小数等价", "3", "3.0", true},
		{"全角竖线不等于三竖线分隔", "A｜｜｜B", "A｜｜｜B", true},
		{"全角数字归一后数值比较", "０.５０", "0.5", true},
	}

	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			if got := SegmentRight(c.s, c.r); got != c.want {
				t.Fatalf("SegmentRight(%q, %q) = %v, 期望 %v", c.s, c.r, got, c.want)
			}
		})
	}
}
