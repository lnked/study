package course

import (
	"regexp"
	"strconv"
	"strings"
)

// Only authorized public prose is translated. Never pass the starter, solution,
// test cases or expected output through these functions.
func AssessmentText(locale, original string) string {
	i, ok := hintLocales[locale]
	if !ok {
		return original
	}
	if text := assessmentTranslations[original][i]; text != "" {
		return text
	}
	if text := coachingTranslations[original][i]; text != "" {
		return text
	}
	return original
}

const (
	parityStart = "Запомните чётность исходного n до вычислений. "
	parityEnd   = " При начислении бонуса используйте исходную чётность."
)

func AssessmentHint(locale, original string) string {
	if suffix, ok := strings.CutPrefix(original, traceInstruction); ok {
		return AssessmentText(locale, traceInstruction) + suffix
	}
	if inner, ok := strings.CutPrefix(original, parityStart); ok && strings.HasSuffix(inner, parityEnd) {
		return AssessmentText(locale, strings.TrimSpace(parityStart)) + " " + AssessmentText(locale, strings.TrimSuffix(inner, parityEnd)) + " " + AssessmentText(locale, strings.TrimSpace(parityEnd))
	}
	return AssessmentText(locale, original)
}

var (
	exampleSuffix = regexp.MustCompile(` Реализуйте Solve\(n int\) (int|string) для разных n\. Пример в main использует n = ([0-9]+)\. Печать оставьте в main\.$`)
	bonusSuffix   = regexp.MustCompile(` Получите итоговый балл\. Если исходное n нечётное, прибавьте к результату ([0-9]+) один раз\. Для чётного n оставьте результат без изменений\.$`)
	branchSuffix  = regexp.MustCompile(`( В отчёте укажите номер маршрута перед ответом в обеих ветвях\.)? Используйте if или switch\. Если условие выполнено, верните («[^»]+»), иначе («[^»]+»)\.$`)
	numbers       = regexp.MustCompile(`[0-9]+`)
)

// Alternate goals contain varying numeric parameters. Preserve each occurrence
// separately, including equal sample values that vary independently on retry.
func alternateGoal(locale, goal string) string {
	var args []string
	key := numbers.ReplaceAllStringFunc(goal, func(value string) string {
		token := "{" + strconv.Itoa(len(args)/2) + "}"
		args = append(args, token, value)
		return token
	})
	if text := AssessmentText(locale, key); text != key {
		return strings.NewReplacer(args...).Replace(text)
	}
	return goal
}

func AssessmentPrompt(locale, original string) string {
	if _, ok := hintLocales[locale]; !ok {
		return original
	}
	example := exampleSuffix.FindStringSubmatch(original)
	if example == nil {
		return AssessmentText(locale, original)
	}
	goal := strings.TrimSuffix(original, example[0])
	var parts []string
	const given = "Дано целое n ≥ 1."
	if rest, ok := strings.CutPrefix(goal, given+" "); ok {
		goal = rest
		parts = append(parts, AssessmentText(locale, given))
	}
	bonus := bonusSuffix.FindStringSubmatch(goal)
	if bonus != nil {
		goal = strings.TrimSuffix(goal, bonus[0])
	}
	branch := branchSuffix.FindStringSubmatch(goal)
	if branch != nil {
		goal = strings.TrimSuffix(goal, branch[0])
	}
	text := AssessmentText(locale, goal)
	if text == goal {
		text = alternateGoal(locale, goal)
	}
	if text == goal {
		return original
	}
	parts = append(parts, text)
	if branch != nil {
		parts = append(parts, strings.NewReplacer("{yes}", branch[2], "{no}", branch[3]).Replace(AssessmentText(locale, "branches")))
	}
	if bonus != nil {
		parts = append(parts, strings.ReplaceAll(AssessmentText(locale, "bonus"), "{bonus}", bonus[1]))
	}
	parts = append(parts, strings.ReplaceAll(AssessmentText(locale, "example "+example[1]), "{n}", example[2]))
	return strings.Join(parts, " ")
}
