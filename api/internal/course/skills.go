package course

import (
	"fmt"
	"strings"
)

func SkillRequirement(stage, id string) string {
	if _, ok := workshops[stage]; !ok {
		return ""
	}
	return "Сохраните подготовку данных в `Solve`. Замените код после комментария `// Решение` и используйте подготовленные данные в вычислениях. Проверка может менять данные при том же `n`."
}

// WorkshopSetup is the fixed prefix of Solve. Comments and layout are not
// part of the contract. The grader replaces only this prefix in a private call.
func WorkshopSetup(stage string) string {
	return strings.ReplaceAll(workshops[stage].setup, "{return}", "{return 0}")
}

// SkillProbe changes the prepared data independently of the argument seen
// by the learner. Input 2 is even, so retries never need a parity bonus.
type SkillProbe struct {
	Setup    string
	Expected string
}

func Probe(stage, id string, variant int, cases []Case) SkillProbe {
	setup := WorkshopSetup(stage)
	if setup == "" {
		return SkillProbe{}
	}
	k := replacementParameter(variant)
	with := func(code string, answer int) SkillProbe { return SkillProbe{code, fmt.Sprintln(answer)} }
	switch stage + "/" + id {
	case "slices/clone":
		// Capture the original backing array even if the learner rebinds a
		// or window. The independent copy may change, the original must not.
		return with(`a:=[]int{8,12,17,5}
window:=a[1:3]
defer func(original []int,before [4]int){
 if [4]int(original)!=before {panic("changed original")}
}(a,[4]int(a))`, 29)
	case "goroutines/workers":
		return with("n=10\n"+setup+"\nn=2", 102)
	case "goroutines/second":
		return with("n=10\n"+setup+"\nn=2", 109)
	case "sync/repeat":
		return with("n=10\n"+setup+"\nn=2\ndefer func(){if results[0]!=20{panic(0)}}()", 31)
	case "sync/final":
		if variant > 1 {
			return with("n=10\n"+setup+fmt.Sprintf("\nn=2\ndefer func(){if results[1]!=%d{panic(0)}}()", 11+k), 21+k)
		}
	case "context/select", "context/child", "context/cause", "context/final":
		answer := 0
		if id == "final" && variant == 1 {
			answer = 2
		}
		return with("ctx,cancel := context.WithCancel(context.Background())\ndefer cancel()\nremaining := n", answer)
	case "sql/final":
		// One inactive row, three active rows. The inactive price stays at
		// index 1, as specified by the original exercise.
		rows := "rows:=[]Row{{4,true},{17,false},{6,true},{3,true}}"
		answer := 13 + 3*k
		if variant == 1 {
			answer = 30
		}
		return with(rows+setup[strings.Index(setup, "\n"):], answer)
	case "backend/final":
		answer := 19 + 3*k
		if variant == 1 {
			answer = 12
		}
		return with("ads:=[]Ad{{12,true},{99,false},{2,true},{5,true}}"+setup[strings.Index(setup, "\n"):], answer)
	case "channels/final":
		answer := 16
		if variant > 1 {
			answer *= k
		}
		return with("ch:=make(chan int,3);ch<-9;ch<-2;ch<-5;close(ch)", answer)
	case "expenses/extra":
		return with("n=10\n"+setup+"\nn=2", 25+5)
	case "middleware/final":
		answer := 12
		if variant > 1 {
			answer = 2 + k*5
		}
		return with("handle:=guard(func(x int)int{return x+5})", answer)
	case "arrays/final":
		answer := 18
		if variant > 1 {
			answer = 11*k + 7
		}
		return with("a:=[3]int{8,5,7};b:=a;b[0]+=3", answer)
	}
	// Most tasks read only the prepared values. Reuse an independently
	// calculated answer for a different even seed, then restore the argument.
	// Mixed tasks also use n in the solution and need their own expectations.
	switch stage + "/" + id {
	case "maps/supply", "maps/new-key", "slices/truncate", "pointers/reset", "pointers/copy", "pointers/redirect",
		"contacts/change", "structs/bulk", "interfaces/bundle", "interfaces/replace", "errors/batch", "packages/extend",
		"goroutines/repair", "goroutines/extend",
		"downloader/retry", "rest/replace", "testing/repair", "testing/extend", "testing/extra", "testing/failures":
		return SkillProbe{}
	}
	if stage == "middleware" {
		return SkillProbe{}
	}
	if id == "final" {
		seed := "n=10\n" + setup + "\nn=2"
		switch stage {
		case "slices":
			if variant == 1 {
				return SkillProbe{}
			}
			return with(seed, 29+k)
		case "pointers":
			if variant == 1 {
				return with(seed, 16)
			}
			return with(seed, 2*(14+k))
		case "methods":
			if variant == 1 {
				return with(seed, 17)
			}
		case "interfaces":
			if variant == 1 {
				return with(seed, 19)
			}
			return with(seed, 12+7*k)
		case "errors":
			if variant == 1 {
				return SkillProbe{}
			}
			return with(seed, 11+k)
		case "expenses":
			if variant == 1 {
				return with(seed, 10-25)
			}
			return with(seed, 12-25-k)
		case "goroutines":
			if variant == 1 {
				return with(seed, 50)
			}
		case "downloader":
			if variant == 1 {
				return with(seed, 8-25)
			}
		case "rest":
			if variant > 1 {
				return with(seed, 17+k)
			}
		case "testing":
			answer := 4
			if variant > 1 {
				answer = 2 * (1 + k)
			}
			return with("cases:=[][2]int{{0,1},{5,1},{-1,0},{2,3}}"+setup[strings.Index(setup, "\n"):], answer)
		}
	}
	for _, c := range cases {
		if c.Input > 2 && c.Input%2 == 0 {
			return SkillProbe{fmt.Sprintf("n=%d\n%s\nn=2", c.Input, setup), c.Expected}
		}
	}
	return SkillProbe{}
}
