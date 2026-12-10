// Package objgrade 是客观题（重点是填空题）逐空判分规则的唯一权威 Go 实现。
//
// 跨仓契约：判分语义同时钉在两张同构的用例表里——
// 本包 objgrade_test.go 的 parityCases（Go 权威），与
// pljp_frontend/src/utils/objectiveAnswers.js 的规范用例表（前端镜像，用例名逐字一致）。
// oj_obj_solution_svr、oj_obj_contest_svr、oj_objective_svr 三个服务一律调用本包，
// 不得再各自复制判分逻辑；改语义必须 Go 与前端同一批改动、用例表同步增删。
//
// 规则（用户拍板的口径）：
//  1. 逐空分隔符固定为 |||，先按原始串拆分，再对每段做 NFKC 归一化
//     （顺序不可颠倒：全角竖线｜｜｜归一化后会变成 |||，先归一化会造成段错位）。
//  2. 标准答案缺失（拆完后每一段都是空，含 ""、纯空白、"|||"）一律判错，绝不因「两边都空」判对。
//  3. 段数不同直接判错；逐段比较 SegmentRight。
//  4. 单空支持英文分号分隔的多个备选答案（NFKC 后拆，全角；同样生效），命中任一即对。
//  5. 两段归一化后都是十进制数时按数值比较（math/big Rat，避免浮点误差；0.5 = 0.50 = +007 的 7）。
//     不支持分数（1/2）、百分号、千分位。
//  6. 全程区分大小写，不做任何大小写折叠。
package objgrade

import (
	"math/big"
	"regexp"
	"strings"

	"golang.org/x/text/unicode/norm"
)

// Separator 多空题「逐空作答」在字符串形态下的分隔符：三个竖线。
// objective 服务、判分、落库、前端共同约定，不要换成别的字符，也无法转义。
const Separator = "|||"

// altSeparator 单空内多个备选答案的分隔符：英文分号（NFKC 归一化后全角；也会变成它）。
const altSeparator = ";"

// decimalPattern 归一化后按数值比较的门槛：十进制整数或小数，可带正号。
var decimalPattern = regexp.MustCompile(`^[+-]?[0-9]+(\.[0-9]+)?$`)

// SplitAnswers 把字符串形态的答案拆成逐空切片：按分隔符拆分，每段去掉首尾空白，空段不丢弃。
// s 不含分隔符时返回长度为 1 的切片（值为 TrimSpace 后的 s），即单空题的 legacy 数据。
func SplitAnswers(s string) []string {
	parts := strings.Split(s, Separator)
	for i, part := range parts {
		parts[i] = strings.TrimSpace(part)
	}

	return parts
}

// JoinAnswers 把逐空答案拼回字符串形态：每段去掉首尾空白后用分隔符连接；切片为空返回空串。
func JoinAnswers(parts []string) string {
	if len(parts) == 0 {
		return ""
	}

	joined := make([]string, len(parts))
	for i, part := range parts {
		joined[i] = strings.TrimSpace(part)
	}

	return strings.Join(joined, Separator)
}

// AnswersRight 逐空比较标准答案与作答：缺失判错、段数对齐后逐段 SegmentRight，全对才判对。
func AnswersRight(stored, reply string) bool {
	storedParts := SplitAnswers(stored)
	// 标准答案缺失（拆完后每一段都是空）一律判错；单段为空（如 "A|||"）不算缺失。
	if allBlank(storedParts) {
		return false
	}

	replyParts := SplitAnswers(reply)
	if len(storedParts) != len(replyParts) {
		return false
	}

	for i := range storedParts {
		if !SegmentRight(storedParts[i], replyParts[i]) {
			return false
		}
	}

	return true
}

// SegmentRight 单个空的判分：先按分号拆标准答案为多个备选，作答归一化后命中任一备选即对；
// 再试数值等价；都不中判错。s、r 均为 SplitAnswers 拆出并 TrimSpace 过的段。
func SegmentRight(s, r string) bool {
	sNormalized := normalize(s)
	rNormalized := normalize(r)

	for _, alt := range strings.Split(sNormalized, altSeparator) {
		if normalize(alt) == rNormalized {
			return true
		}
	}

	if decimalPattern.MatchString(sNormalized) && decimalPattern.MatchString(rNormalized) {
		sRat, okS := new(big.Rat).SetString(sNormalized)
		rRat, okR := new(big.Rat).SetString(rNormalized)
		if okS && okR {
			return sRat.Cmp(rRat) == 0
		}
	}

	return false
}

// allBlank 拆完后每一段都是空才算标准答案缺失。
func allBlank(parts []string) bool {
	for _, part := range parts {
		if part != "" {
			return false
		}
	}

	return true
}

// normalize Unicode NFKC 归一化 + 去首尾空白：全角Ａ→A、全角空格→空格、全角；→; 等。
// 不做大小写折叠（判分区分大小写是拍板口径）。
func normalize(s string) string {
	return strings.TrimSpace(norm.NFKC.String(s))
}
