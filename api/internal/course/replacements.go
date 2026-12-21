package course

import (
	"fmt"
	"strings"
)

// Replacing only the example argument would let a disclosed Solve pass unchanged.
// Each replacement has a new requirement inside Solve. Bound all sizes and costs.
const replacementCount = 47

func replacementParameter(v int) int { return 4 + (v-2)%replacementCount }

type alternate struct {
	goal, body string
	answer     func(n, k int) int
}

func replacement(stage string, v int, title string) numericTask {
	k := replacementParameter(v)
	spec := alternates[stage]
	render := func(text string) string { return strings.ReplaceAll(text, "{k}", fmt.Sprint(k)) }
	return numericTask{"final", title, render(spec.goal), render(spec.body), func(n int) int { return spec.answer(n, k) }}
}

var alternates = map[string]alternate{
	"arrays":     {"Умножьте первый элемент копии на {k} и прибавьте последний элемент исходного массива.", "return b[0]*{k}+a[len(a)-1]", func(n, k int) int { return (k+1)*n + 3*k + 5 }},
	"slices":     {"Добавьте к window число n+{k} через append и просуммируйте расширенное окно.", "window=append(window,n+{k}); total:=0;for _,v:=range window{total+=v};return total", func(n, k int) int { return 3*n + 7 + k }},
	"maps":       {"Удалите кофе и запишите в ключ «сок» {k} упаковок. Верните общую стоимость товаров, если упаковка чая стоит 2, а сока 3.", `delete(stock,"кофе");stock["сок"]={k};return stock["чай"]*2+stock["сок"]*3`, func(n, k int) int { return 2*n + 2 + 3*k }},
	"strings":    {"Замените каждую Я последовательностью из {k} звёздочек. Верните длину результата в байтах.", `return len(strings.ReplaceAll(s,"Я",strings.Repeat("*",{k})))`, func(n, k int) int { return k*n + 1 }},
	"pointers":   {"Увеличьте значение по адресу p на {k} и верните произведение обновлённого value и n.", "*p+={k};return value*n", func(n, k int) int { return n * (n + 4 + k) }},
	"contacts":   {"Запишите Анну под именем Аня с добавочным номером на {k} больше прежнего. Удалите старую запись. Сложите результаты поиска по обоим именам.", `book["Аня"]=lookup("Анна")+{k};delete(book,"Анна");return lookup("Анна")+lookup("Аня")`, func(n, k int) int { return n + k + 4 }},
	"structs":    {"Добавьте {k} единиц товара в заказ sale и верните стоимость увеличенного заказа с доставкой за 9.", "sale.Count+={k};return sale.Price*sale.Count+9", func(n, k int) int { return (n-2)*(3+k) + 9 }},
	"methods":    {"Внесите через Add ещё {k} монет и вызовите Double. Верните его результат.", "wallet.Add({k});return wallet.Double()", func(n, k int) int { return 2*n + 10 + 2*k }},
	"interfaces": {"К стоимости item прибавьте стоимость {k} билетов Ticket(n+3), используя Cost.", "return item.Cost()+{k}*Ticket(n+3).Cost()", func(n, k int) int { return n + 2 + k*(n+5) }},
	"errors": {"Вызовите charge для n−{k}. Если получена ошибка, добавьте к amount резерв {k}. При успехе прибавьте к amount результат вызова.", "x,e:=charge(n-{k});if e!=nil{return amount+{k}};return amount+x", func(n, k int) int {
		if n < k {
			return n + 1 + k
		}
		return 2*n + 2 - k
	}},
	"packages": {"Добавьте к text десятичную запись числа {k} справа. Преобразуйте новую строку через Atoi, при ошибке верните value.", `x,e:=strconv.Atoi(text+strconv.Itoa({k}));if e!=nil{return value};return x`, func(n, k int) int {
		if k < 10 {
			return 100*n + k
		}
		return 1000*n + k
	}},
	"generics":   {"Преобразуйте все элементы items в int64, добавьте {k}. Верните результат Sum в виде int.", "var a []int64;for _,x:=range items{a=append(a,int64(x))};return int(Sum(append(a,{k})))", func(n, k int) int { return 2*n + 3 + k }},
	"files":      {"Допишите к прочитанным байтам {k} копий строки go и верните число байтов результата.", `return len(append(data,strings.Repeat("go",{k})...))`, func(n, k int) int { return 2*n + 2*k }},
	"json":       {"Увеличьте количество item на {k} и цену на 1. Верните итоговую стоимость.", "item.Count+={k};item.Price++;return item.Price*item.Count", func(n, k int) int { return (n + 1) * (k + 3) }},
	"time":       {"Добавьте к elapsed {k} минут и переведите новую длительность в секунды.", "return int((elapsed+{k}*time.Minute)/time.Second)", func(n, k int) int { return 60*(n+k) + 30 }},
	"expenses":   {"Прибавьте к расходам на еду {k} копеек. Вычтите все расходы из бюджета 6*n циклом по totals.", `totals["еда"]+={k};left:=6*n;for _,v:=range totals{left-=v};return left`, func(n, k int) int { return 4*n - 5 - k }},
	"goroutines": {"Новая горутина должна отправить через result сумму square и {k}. Получите значение и удвойте его.", "go func(){result<-square+{k}}();return 2*(<-result)", func(n, k int) int { return 2*n*n + 2*k }},
	"channels":   {"Прочитайте канал через range. Каждое полученное число умножьте на {k} перед сложением.", "sum:=0;for v:=range ch{sum+=v*{k}};return sum", func(n, k int) int { return k * (2*n + 3) }},
	"sync":       {"После Wait запустите в группе ещё одну задачу, которая увеличит results[1] на {k}. Дождитесь её и сложите оба результата.", "wg.Go(func(){results[1]+={k}});wg.Wait();return results[0]+results[1]", func(n, k int) int { return 2*n + 1 + k }},
	"context":    {"Если контекст отменён, оцените стоимость повторной обработки remaining задач по {k} единиц плюс один запуск. Иначе верните 0.", "if ctx.Err()==context.Canceled{return remaining*{k}+1};return 0", func(n, k int) int { return k*n - k + 1 }},
	"downloader": {"Каждый из двух успешных файлов имеет заголовок длиной {k} байт сверх данных. Верните общий размер с заголовками.", "return total+2*{k}", func(n, k int) int { return 2*n + 5 + 2*k }},
	"http":       {"Получены {k} одинаковых ответов со статусом 200. Прибавьте к размеру каждого тела один байт перевода строки и верните суммарный размер тел.", "return {k}*(size+1)", func(n, k int) int { return 2*k*n + k }},
	"rest":       {"Удалите объявление 1 и создайте объявление 3 с ценой n+{k}. Просуммируйте оставшиеся цены.", "delete(ads,1);ads[3]=n+{k};sum:=0;for _,x:=range ads{sum+=x};return sum", func(n, k int) int { return 2*n + 5 + k }},
	"sql":        {"Для каждой активной строки прибавьте {k} к её цене. Вычислите новую сумму только по активным строкам.", "for _,r:=range rows {if r.Active{sum+={k}}};return sum", func(n, k int) int { return 2*n + 4 + 2*k }},
	"auth":       {"К каждой цене владельца 1 добавьте сбор {k}. Верните обновлённую сумму этого владельца.", "for _,ad:=range items{if ad.Owner==1{total+={k}}};return total", func(n, k int) int { return 2*n + 3 + 2*k }},
	"middleware": {"Примените handle к n ровно {k} раз подряд, передавая результат следующему вызову. Верните последнее значение.", "for i:=0;i<{k};i++{n=handle(n)};return n", func(n, k int) int { return n + 2*k }},
	"testing":    {"Добавьте {k} ошибочных случаев с входом 2 и ожиданием 9. Умножьте число несовпадений на n.", "for i:=0;i<{k};i++{cases=append(cases,[2]int{2,9})};return n*(len(cases)-passed)", func(n, k int) int { return n * k }},
	"docker":     {"Распределите нагрузку между {k} репликами с одинаковым limit, оставляя один слот свободным в каждой. Верните число рабочих слотов.", "return {k}*(limit-1)", func(n, k int) int { return k*n - k }},
	"backend":    {"К стоимости каждого опубликованного объявления прибавьте доставку за {k}. Верните суммарную стоимость видимых предложений.", "sum:=0;for _,p:=range visible{sum+=p+{k}};return sum", func(n, k int) int { return 2*n + 2 + 2*k }},
}
