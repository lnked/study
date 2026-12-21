package course

import (
	"math/bits"
	"strconv"
)

// local is the final prepared variable that would otherwise be unused in a
// runnable starter. The exercises build on the same setup as the walkthrough.
type practice struct {
	local, tip string
	tasks      [5]numericTask
}

var workshopPractice = map[string]practice{
	"arrays": {"b", "Сначала выпишите обе строки из трёх элементов и отметьте, где изменилась копия.", [5]numericTask{
		{"middle", "Середина", "Верните элемент a с индексом 1.", `return a[1]`, func(n int) int { return n + 2 }},
		{"total", "Сумма массива", "Сложите все элементы исходного массива в цикле.", `sum:=0
for _,x:=range a {sum+=x}
return sum`, func(n int) int { return 3*n + 7 }},
		{"swap", "Обмен в копии", "Поменяйте первый и последний элементы b местами. Верните удвоенный первый элемент копии.", `b[0],b[2]=b[2],b[0]
return 2*b[0]`, func(n int) int { return 2*n + 10 }},
		{"overwrite", "Запись по индексу", "Запишите в середину b сумму крайних элементов b и единицы. Верните новое значение.", `b[1]=b[0]+b[2]+1
return b[1]`, func(n int) int { return 2*n + 9 }},
		{"dot", "Попарное произведение", "Перемножьте элементы a и b с одинаковыми индексами и сложите произведения.", `sum:=0
for i,x:=range a{sum+=x*b[i]}
return sum`, func(n int) int { return 3*n*n + 17*n + 29 }},
	}},
	"slices": {"window", "Сопоставьте индексы окна с индексами исходного слайса.", [5]numericTask{
		{"first", "Начало окна", "Верните удвоенную первую величину window.", `return window[0]*2`, func(n int) int { return 2*n + 6 }},
		{"sum", "Сумма окна", "Сложите элементы window циклом range.", `s:=0
for _,v:=range window{s+=v}
return s`, func(n int) int { return 2*n + 7 }},
		{"tail", "Хвост", "Создайте срез двух последних элементов a и сложите их.", `tail:=a[len(a)-2:]
return tail[0]+tail[1]`, func(n int) int { return 2*n + 10 }},
		{"clone", "Отдельная копия", "Скопируйте window в новый слайс. Увеличьте первый элемент копии на 5 и прибавьте к нему первый элемент окна.", `c:=append([]int(nil),window...)
c[0]+=5
return c[0]+window[0]`, func(n int) int { return 2*n + 11 }},
		{"truncate", "Укоротить окно", "Оставьте в window один элемент. Добавьте n+1 через append и верните сумму элементов нового окна.", `window=append(window[:1],n+1)
return window[0]+window[1]`, func(n int) int { return 2*n + 4 }},
	}},
	"maps": {"stock", "Чтение отсутствующего ключа даёт ноль. Обход словаря не гарантирует порядок.", [5]numericTask{
		{"sale", "Продажа", "Спишите одну упаковку чая и верните остаток чая.", `stock["чай"]--
return stock["чай"]`, func(n int) int { return n }},
		{"supply", "Поставка", "Добавьте n упаковок кофе и верните остаток кофе.", `stock["кофе"]+=n
return stock["кофе"]`, func(n int) int { return n + 2 }},
		{"new-key", "Новый товар", "Добавьте какао в количестве n. Верните сумму остатков всех товаров через range.", `stock["какао"]=n
s:=0
for _,v:=range stock{s+=v}
return s`, func(n int) int { return 2*n + 3 }},
		{"reserve", "Резерв", "Если ключа «резерв» нет, запишите туда половину запаса чая с округлением вниз. Верните резерв.", `if _,ok:=stock["резерв"];!ok{stock["резерв"]=stock["чай"]/2}
return stock["резерв"]`, func(n int) int { return (n + 1) / 2 }},
		{"value", "Стоимость склада", "Чай стоит 3 рубля, кофе 5. Посчитайте стоимость всего запаса.", `return stock["чай"]*3+stock["кофе"]*5`, func(n int) int { return 3*n + 13 }},
	}},
	"strings": {"s", "Сравните число байтов и число рун в букве Я и в знаке восклицания.", [5]numericTask{
		{"count", "Повторения", "Узнайте, сколько раз Я встречается в s.", `return strings.Count(s,"Я")`, func(n int) int { return n }},
		{"trim", "Суффикс", "Удалите заключительный восклицательный знак и посчитайте байты.", `return len(strings.TrimSuffix(s,"!"))`, func(n int) int { return 2 * n }},
		{"double", "Конкатенация", "Соедините две копии s и посчитайте руны результата.", `return len([]rune(s+s))`, func(n int) int { return 2*n + 2 }},
		{"index", "Поиск разделителя", "Найдите байтовый индекс последнего ! в строке с префиксом Go! и текстом s, используя LastIndex.", `return strings.LastIndex("Go!"+s,"!")`, func(n int) int { return 2*n + 3 }},
		{"join", "Склейка", "Соедините две копии s через один пробел и верните длину в байтах.", `return len(strings.Join([]string{s,s}," "))`, func(n int) int { return 4*n + 3 }},
	}},
	"pointers": {"p", "Следите, на какую переменную указывает p после каждой операции.", [5]numericTask{
		{"increment", "Изменение на месте", "Увеличьте значение по адресу p на 1. Верните value.", `(*p)++
return value`, func(n int) int { return n + 5 }},
		{"reset", "Замена", "Запишите через указатель тройное n и верните value.", `*p=3*n
return value`, func(n int) int { return 3 * n }},
		{"copy", "Независимая переменная", "Скопируйте значение по адресу p, обнулите исходную переменную и верните копию плюс n.", `saved:=*p
*p=0
return saved+n`, func(n int) int { return 2*n + 4 }},
		{"alias", "Два указателя", "Сохраните p в q. Прибавьте через q семь и верните значение через p.", `q:=p
*q+=7
return *p`, func(n int) int { return n + 11 }},
		{"redirect", "Смена адреса", "Перенаправьте p на n, удвойте n через p. Сложите n и прежнюю переменную value.", `p=&n
*p*=2
return n+value`, func(n int) int { return 3*n + 4 }},
	}},
	"contacts": {"lookup", "Используйте lookup для чтения. После удаления проверьте, какой код возвращает поиск.", [5]numericTask{
		{"second", "Второй абонент", "Верните внутренний номер Бориса.", `return lookup("Борис")`, func(n int) int { return n + 2 }},
		{"change", "Новая линия", "Замените номер Анны на n+11. Верните результат поиска Анны.", `book["Анна"]=n+11
return lookup("Анна")`, func(n int) int { return n + 11 }},
		{"create", "Добавление", "Запишите Вере сумму номеров Анны и Бориса. Верните номер Веры.", `book["Вера"]=lookup("Анна")+lookup("Борис")
return lookup("Вера")`, func(n int) int { return 2*n + 7 }},
		{"remove", "Удаление", "Удалите Бориса. Сложите результаты поиска Анны и Бориса после удаления.", `delete(book,"Борис")
return lookup("Борис")+lookup("Анна")`, func(n int) int { return n + 4 }},
		{"fallback", "Запасной номер", "Если Веры нет, верните удвоенный номер Бориса, иначе номер Веры.", `if x:=lookup("Вера");x!=-1{return x}
return 2*lookup("Борис")`, func(n int) int { return 2*n + 4 }},
	}},
	"structs": {"sale", "Перепишите поля order и sale в две колонки. Цена меняется только у копии.", [5]numericTask{
		{"base", "Цена без скидки", "Верните цену единицы товара до скидки.", `return order.Price`, func(n int) int { return n }},
		{"discount", "После скидки", "Посчитайте стоимость всех товаров в sale без доставки.", `return sale.Price*sale.Count`, func(n int) int { return 3*n - 6 }},
		{"bulk", "Оптовая партия", "Установите количество order равным n. Найдите сумму этого заказа.", `order.Count=n
return order.Price*order.Count`, func(n int) int { return n * n }},
		{"extra", "Добавить товар", "Увеличьте количество в order на один и верните стоимость.", `order.Count++
return order.Count*order.Price`, func(n int) int { return 4 * n }},
		{"mix", "Два заказа", "Сложите полные стоимости заказов order и sale.", `return order.Count*order.Price+sale.Count*sale.Price`, func(n int) int { return 6*n - 6 }},
	}},
	"methods": {"wallet", "Add меняет баланс, Double возвращает число и оставляет баланс прежним.", [5]numericTask{
		{"debit", "Списание", "Вызовите Add с −3. Верните оставшийся баланс.", `wallet.Add(-3)
return wallet.Balance`, func(n int) int { return n + 2 }},
		{"bonus", "Начисление процентов", "Добавьте целую половину текущего баланса через Add и прочитайте баланс.", `wallet.Add(wallet.Balance/2)
return wallet.Balance`, func(n int) int { return (n + 5) * 3 / 2 }},
		{"copy", "Копия кошелька", "Скопируйте wallet. Внесите 4 в копию и сложите оба баланса.", `other:=wallet
other.Add(4)
return wallet.Balance+other.Balance`, func(n int) int { return 2*n + 14 }},
		{"chain", "Метод внутри вызова", "Внесите через Add результат Double и верните баланс.", `wallet.Add(wallet.Double())
return wallet.Balance`, func(n int) int { return 3*n + 15 }},
		{"twice", "Два платежа", "Внесите 2 и 3 двумя вызовами и верните Double после обоих.", `wallet.Add(2)
wallet.Add(3)
return wallet.Double()`, func(n int) int { return 2*n + 20 }},
	}},
	"interfaces": {"item", "Вызовите Cost у значения типа Price, даже если его конкретный тип неизвестен.", [5]numericTask{
		{"pair", "Два билета", "Найдите стоимость двух одинаковых билетов item.", `return 2*item.Cost()`, func(n int) int { return 2*n + 4 }},
		{"replace", "Подмена тарифа", "Присвойте item билет Ticket(n+5). Верните его стоимость через интерфейс.", `item=Ticket(n+5)
return item.Cost()`, func(n int) int { return n + 7 }},
		{"list", "Набор тарифов", "Создайте []Price из item и Ticket(4), сложите результаты Cost в цикле.", `sum:=0
for _,v:=range []Price{item,Ticket(4)}{sum+=v.Cost()}
return sum`, func(n int) int { return n + 8 }},
		{"discount", "Половина тарифа", "Верните целую половину цены item после вызова Cost.", `return item.Cost()/2`, func(n int) int { return (n + 2) / 2 }},
		{"bundle", "Групповой тариф", "Для n пассажиров купите по билету item. Найдите общую сумму.", `return n*item.Cost()`, func(n int) int { return n*n + 2*n }},
	}},
	"errors": {"amount", "Проверьте ошибку сразу после каждого вызова charge.", [5]numericTask{
		{"repeat", "Второе списание", "Передайте amount в charge. При ошибке верните 0, иначе новый результат.", `v,e:=charge(amount)
if e!=nil{return 0}
return v`, func(n int) int { return n + 2 }},
		{"fallback", "Запасной платёж", "Вызовите charge(-1). При ошибке верните половину amount нацело, иначе 0.", `if _,e:=charge(-1);e!=nil{return amount/2}
return 0`, func(n int) int { return (n + 1) / 2 }},
		{"free", "Нулевая сумма", "Прибавьте к amount удвоенный результат charge(0). Если вызов завершился ошибкой, верните 0.", `v,e:=charge(0)
if e!=nil{return 0}
return amount+2*v`, func(n int) int { return n + 3 }},
		{"combined", "Объединение", "Вызовите charge для удвоенного amount. Верните 0 при ошибке, иначе сумму после комиссии.", `v,e:=charge(2*amount)
if e!=nil{return 0}
return v`, func(n int) int { return 2*n + 3 }},
		{"batch", "Пакет операций", "Сложите успешные результаты charge для amount, −1, 0 и n. Ошибочные операции пропускайте.", `s:=0
for _,x:=range []int{amount,-1,0,n}{if v,e:=charge(x);e==nil{s+=v}}
return s`, func(n int) int { return 2*n + 4 }},
	}},
	"packages": {"value", "Itoa возвращает строку, Atoi возвращает число и ошибку. Используйте уже разобранное значение.", [5]numericTask{
		{"increment", "Соседнее число", "Верните следующее за value целое число.", `return value+1`, func(n int) int { return 10*n + 1 }},
		{"digits", "Количество цифр", "Преобразуйте value обратно в строку и верните число цифр.", `return len(strconv.Itoa(value))`, func(n int) int { return len(strconv.Itoa(n)) + 1 }},
		{"prefix", "Префикс", "Добавьте слева к text единицу. Верните результат Atoi или value при ошибке.", `x,e:=strconv.Atoi("1"+text)
if e!=nil{return value}
return x`, func(n int) int { return prefixValue(n) }},
		{"binary", "Запись в двоичной системе", "Верните длину двоичной записи value через FormatInt.", `return len(strconv.FormatInt(int64(value),2))`, func(n int) int { return bits.Len(uint(n * 10)) }},
		{"roundtrip", "Смена основания", "Разберите text как целое основанием 16. При ошибке верните value.", `x,e:=strconv.ParseInt(text,16,32)
if e!=nil{return value}
return int(x)`, func(n int) int { return hexDigits(n) }},
	}},
	"generics": {"items", "Sum выводит тип из переданного слайса. Если результат int64, для возврата нужен int.", [5]numericTask{
		{"tail", "Последняя позиция", "Вызовите Sum для последнего элемента items, передав слайс.", `return Sum(items[2:])`, func(n int) int { return n }},
		{"append", "Дополнительная позиция", "Добавьте к items число 4 и передайте новый слайс в Sum.", `return Sum(append(items,4))`, func(n int) int { return 2*n + 7 }},
		{"repeat", "Два набора", "Сложите два одинаковых набора с помощью Sum и append.", `return Sum(append(items,items...))`, func(n int) int { return 4*n + 6 }},
		{"explicit", "Явный тип", "Передайте в Sum[int] три копии первого значения items.", `return Sum[int]([]int{items[0],items[0],items[0]})`, func(n int) int { return 3 * n }},
		{"negative", "Отрицательное значение", "Добавьте к items число −5 и найдите итог через Sum.", `return Sum(append(items,-5))`, func(n int) int { return 2*n - 2 }},
	}},
	"files": {"data", "После проверки ошибок работайте с прочитанным срезом data, а не с именем файла.", [5]numericTask{
		{"newline", "Конец строки", "Допишите к data байт перевода строки и верните новую длину.", `return len(append(data,'\n'))`, func(n int) int { return 2*n + 1 }},
		{"prefix", "Заголовок", "Добавьте к прочитанной строке префикс Go: и определите длину результата.", `return len("Go:"+string(data))`, func(n int) int { return 2*n + 3 }},
		{"trim", "Удаление префикса", "Удалите только первое go из прочитанной строки и посчитайте оставшиеся байты.", `return len(strings.TrimPrefix(string(data),"go"))`, func(n int) int { return 2*n - 2 }},
		{"split", "Разбиение", "Разделите прочитанный текст по go через strings.Split. Сколько частей получилось вместе с пустыми?", `return len(strings.Split(string(data),"go"))`, func(n int) int { return n + 1 }},
		{"repeat", "Две копии", "Запишите две копии data подряд в файл copy.txt. Верните размер через Stat или 0 при ошибке.", `if os.WriteFile("copy.txt",append(data,data...),0600)!=nil{return 0}
info,e:=os.Stat("copy.txt")
if e!=nil{return 0}
return int(info.Size())`, func(n int) int { return 4 * n }},
	}},
	"json": {"item", "Используйте поля структуры после Unmarshal. При ошибках нового преобразования верните 0.", [5]numericTask{
		{"increment", "Изменение поля", "Увеличьте цену восстановленного товара на один и верните её.", `item.Price++
return item.Price`, func(n int) int { return n + 1 }},
		{"remove", "Одна покупка", "Уменьшите количество на 1 и верните стоимость остатка.", `item.Count--
return item.Count*item.Price`, func(n int) int { return 2 * n }},
		{"fields", "Два поля", "Разберите raw как map[string]int и верните сумму двух полей.", `var fields map[string]int
if json.Unmarshal(raw,&fields)!=nil{return 0}
return fields["Price"]+fields["Count"]`, func(n int) int { return n + 3 }},
		{"nested", "Вложенный объект", "Закодируйте []Item{item,item}, декодируйте в новый слайс и сложите стоимость товаров с учётом количества.", `b,e:=json.Marshal([]Item{item,item})
if e!=nil{return 0}
var items []Item
if json.Unmarshal(b,&items)!=nil{return 0}
s:=0
for _,x:=range items{s+=x.Price*x.Count}
return s`, func(n int) int { return 6 * n }},
		{"parse", "Частичное обновление", "Декодируйте JSON с единственным полем Count, равным 4, в уже заполненный item. Верните стоимость.", `if json.Unmarshal([]byte("{\"Count\":4}"),&item)!=nil{return 0}
return item.Price*item.Count`, func(n int) int { return 4 * n }},
	}},
	"time": {"elapsed", "Для деления длительности на единицу времени используйте time.Second, time.Minute или time.Hour.", [5]numericTask{
		{"milliseconds", "Миллисекунды", "Верните длительность в целых миллисекундах.", `return int(elapsed.Milliseconds())`, func(n int) int { return 60000*n + 30000 }},
		{"rounded", "Округление", "Округлите длительность до ближайшей минуты методом Round. Верните число минут.", `return int(elapsed.Round(time.Minute)/time.Minute)`, func(n int) int { return n + 1 }},
		{"subtract", "Поправка", "Уменьшите длительность на 30 секунд и верните число секунд.", `return int((elapsed-30*time.Second)/time.Second)`, func(n int) int { return 60 * n }},
		{"triple", "Три интервала", "Найдите число полных минут в трёх таких интервалах вместе.", `return int(3*elapsed/time.Minute)`, func(n int) int { return 3*n + 1 }},
		{"shift", "Сдвиг времени", "Прибавьте к elapsed один час и верните длительность в секундах.", `return int((elapsed+time.Hour)/time.Second)`, func(n int) int { return 60*n + 3630 }},
	}},
	"expenses": {"totals", "Итог категории уже включает все её строки. Не считайте повторяющийся ключ дважды.", [5]numericTask{
		{"ride", "Проезд", "Прочитайте сумму расходов на проезд.", `return totals["проезд"]`, func(n int) int { return n + 1 }},
		{"refund", "Возврат", "Уменьшите расходы на еду на 2 и верните новый итог этой категории.", `totals["еда"]-=2
return totals["еда"]`, func(n int) int { return n + 2 }},
		{"twice", "Два дня", "Такая же еда куплена ещё раз. Найдите расходы на еду за два дня.", `return totals["еда"]*2`, func(n int) int { return 2*n + 8 }},
		{"average", "Средняя покупка", "Найдите целую часть средней стоимости одной операции по всем строкам.", `s:=0
for _,row:=range rows{s+=row.Amount}
return s/len(rows)`, func(n int) int { return (2*n + 5) / 3 }},
		{"extra", "Новая категория", "Добавьте расходы на книги в размере n+3 и верните сумму всех категорий.", `totals["книги"]=n+3
sum:=0
for _,v:=range totals{sum+=v}
return sum`, func(n int) int { return 3*n + 8 }},
	}},
	"goroutines": {"square", "Получите значение из канала после запуска отправителя, не используйте Sleep.", [5]numericTask{
		{"square", "Результат работника", "Верните сам квадрат, полученный из result.", `return square`, func(n int) int { return n * n }},
		{"double", "Обработка результата", "Запустите горутину, которая удвоит square. Получите ответ через result.", `go func(){result<-2*square}()
return <-result`, func(n int) int { return 2 * n * n }},
		{"second", "Ещё один квадрат", "Вычислите в новой горутине квадрат n+1 и сложите его с square.", `go func(x int){result<-x*x}(n+1)
return square+<-result`, func(n int) int { return 2*n*n + 2*n + 1 }},
		{"workers", "Два отправителя", "Две горутины отправляют в result значения n и square. Получите оба и сложите.", `go func(){result<-n}()
go func(){result<-square}()
return <-result + <-result`, func(n int) int { return n*n + n }},
		{"pipeline", "Передача по цепочке", "Отправьте square+1 в result из горутины, затем верните утроенный ответ.", `go func(){result<-square+1}()
return 3*(<-result)`, func(n int) int { return 3*n*n + 3 }},
	}},
	"channels": {"ch", "Закрытый канал сначала отдаёт сохранённые значения. После опустошения второе значение при чтении ложно.", [5]numericTask{
		{"product", "Произведение", "Получите два значения из ch и перемножьте их.", `a,b:=<-ch,<-ch
return a*b`, func(n int) int { return n * (n + 3) }},
		{"weights", "Вес первого", "Первое число учтите дважды, второе один раз. Верните сумму.", `a,b:=<-ch,<-ch
return 2*a+b`, func(n int) int { return 3*n + 3 }},
		{"buffer", "Остаток буфера", "Удвойте первое прочитанное число и прибавьте количество оставшихся в ch значений.", `x:=<-ch
return 2*x+len(ch)`, func(n int) int { return 2*n + 1 }},
		{"average", "Среднее", "Найдите целую часть среднего двух значений канала.", `return (<-ch + <-ch)/2`, func(n int) int { return n + 1 }},
		{"closed", "Завершение", "Прочитайте два числа и проверьте, закрыт ли пустой канал. Если да, верните удвоенное второе число, иначе 0.", `<-ch
last:=<-ch
if _,ok:=<-ch;!ok{return 2*last}
return 0`, func(n int) int { return 2*n + 6 }},
	}},
	"sync": {"results", "Читайте результаты только после Wait. При добавлении новой задачи сначала увеличьте счётчик группы.", [5]numericTask{
		{"product", "Совместный результат", "Перемножьте результаты двух работников после Wait.", `return results[0]*results[1]`, func(n int) int { return n * (n + 1) }},
		{"weighted", "Приоритет", "Сложите первый результат с утроенным вторым.", `return results[0]+3*results[1]`, func(n int) int { return 4*n + 3 }},
		{"repeat", "Вторая группа", "После первого Wait запустите ещё одну задачу через wg.Go. Пусть она удвоит первый результат. Дождитесь её и сложите результаты.", `wg.Go(func(){results[0]*=2})
wg.Wait()
return results[0]+results[1]`, func(n int) int { return 3*n + 1 }},
		{"squares", "Сумма квадратов", "После завершения группы просуммируйте квадраты результатов в цикле.", `s:=0
for _,v:=range results{s+=v*v}
return s`, func(n int) int { return 2*n*n + 2*n + 1 }},
		{"mutex", "Защита суммы", "Две новые горутины прибавляют к общей сумме удвоенные результаты. Используйте Mutex и дождитесь обеих через wg.", `var mu sync.Mutex
s:=0
for _,x:=range results{wg.Go(func(){mu.Lock();s+=2*x;mu.Unlock()})}
wg.Wait()
return s`, func(n int) int { return 4*n + 2 }},
	}},
	"context": {"remaining", "Проверьте сигнал Done перед продолжением работы. Повторный cancel безопасен.", [5]numericTask{
		{"select", "Ожидание сигнала", "Если Done уже закрыт, верните удвоенный remaining, иначе 0. Используйте select.", `select{case <-ctx.Done():return 2*remaining;default:return 0}`, func(n int) int { return 2*n - 2 }},
		{"child", "Дочерняя задача", "Создайте дочерний контекст. Если он тоже отменён, верните remaining+1, иначе 0.", `child,stop:=context.WithCancel(ctx)
defer stop()
if child.Err()==context.Canceled{return remaining+1}
return 0`, func(n int) int { return n }},
		{"cause", "Причина отмены", "При context.Cause(ctx) равном context.Canceled верните remaining+5. Иначе верните 0.", `if context.Cause(ctx)==context.Canceled{return remaining+5}
return 0`, func(n int) int { return n + 4 }},
		{"again", "Повторный сигнал", "Вызовите cancel повторно. При отменённом контексте вычтите из remaining ещё одно задание. Верните остаток.", `cancel()
if ctx.Err()!=nil{remaining--}
return remaining`, func(n int) int { return n - 2 }},
		{"fresh", "Новый контекст", "Создайте независимый контекст Background. Если он активен, распределите remaining поровну на две группы и верните размер одной без остатка.", `fresh:=context.Background()
if fresh.Err()==nil{return remaining/2}
return 0`, func(n int) int { return (n - 1) / 2 }},
	}},
	"downloader": {"total", "Сумма total содержит только два успешных ответа. Единица измерения — байт.", [5]numericTask{
		{"payload", "Полезная нагрузка", "В каждом успешном ответе один служебный байт. Верните общий размер полезной нагрузки.", `return total-2`, func(n int) int { return 2*n + 3 }},
		{"budget", "Оплата", "Первый байт каждой загрузки бесплатный, остальные стоят по 3. Найдите стоимость двух успешных загрузок.", `return (total-2)*3`, func(n int) int { return 6*n + 9 }},
		{"blocks", "Блоки данных", "Разместите успешные данные в общих блоках по 4 байта. Сколько блоков нужно с учётом неполного?", `return (total+3)/4`, func(n int) int { return (2*n + 8) / 4 }},
		{"retry", "Повторная загрузка", "Повторная попытка вернула Result с Size равным n и OK равным true. При успехе прибавьте размер к total и верните итог.", `retry:=Result{n,true}
if retry.OK{total+=retry.Size}
return total`, func(n int) int { return 3*n + 5 }},
		{"reserve", "Копия", "К исходному объёму успешных загрузок прибавьте резервную копию и заголовок 10 байт. Верните итог.", `return total*2+10`, func(n int) int { return 4*n + 20 }},
	}},
	"http": {"size", "Для этого примера тело состоит из повторов go. Учитывайте длину в байтах, включая добавленные символы.", [5]numericTask{
		{"newline", "Строка ответа", "При статусе 200 добавьте к размеру тела байт перевода строки. Верните полученный размер.", `if status==200{size++}
return size`, func(n int) int { return 2*n + 1 }},
		{"headers", "Заголовки", "Заголовки занимают 48 байт. Вычислите полный размер ответа с телом.", `return size+48`, func(n int) int { return 2*n + 48 }},
		{"chunks", "Части ответа", "Разбейте тело на части длиной до 3 байт. Верните количество частей.", `return (size+2)/3`, func(n int) int { return (2*n + 2) / 3 }},
		{"range", "Диапазон", "Верните размер тела без первого байта.", `return size-1`, func(n int) int { return 2*n - 1 }},
		{"transfer", "Объём передачи", "Было три одинаковых GET и один HEAD без тела. Посчитайте общий объём тел.", `return size*3`, func(n int) int { return 6 * n }},
	}},
	"rest": {"ads", "Идентификатор записи служит ключом ads. Изменяйте только указанные записи.", [5]numericTask{
		{"second", "Второй ресурс", "Получите цену объявления 2.", `return ads[2]`, func(n int) int { return n + 5 }},
		{"create", "POST", "Создайте объявление 3 с ценой, равной удвоенной цене объявления 1. Верните цену новой записи.", `ads[3]=2*ads[1]
return ads[3]`, func(n int) int { return 2*n + 6 }},
		{"replace", "PUT", "Замените цену объявления 2 на n+8 и верните сумму двух цен.", `ads[2]=n+8
return ads[1]+ads[2]`, func(n int) int { return 2*n + 11 }},
		{"patch", "PATCH", "Уменьшите цену объявления 1 на 2 и верните новую цену.", `ads[1]-=2
return ads[1]`, func(n int) int { return n + 1 }},
		{"fallback", "Пропущенный ID", "Получите цену объявления 3. Если его нет, верните целую половину цены объявления 2.", `if x,ok:=ads[3];ok{return x}
return ads[2]/2`, func(n int) int { return (n + 5) / 2 }},
	}},
	"sql": {"sum", "Применяйте условие WHERE до вычисления агрегата. В rows одна неактивная строка.", [5]numericTask{
		{"minimum", "MIN", "Найдите минимальную цену активной строки циклом по rows.", `best:=sum
for _,r:=range rows{if r.Active&&r.Price<best{best=r.Price}}
return best`, func(n int) int { return n }},
		{"maximum", "MAX", "Верните максимальную активную цену.", `best:=0
for _,r:=range rows{if r.Active&&r.Price>best{best=r.Price}}
return best`, func(n int) int { return n + 4 }},
		{"inactive", "Обратный фильтр", "Верните суммарную стоимость строк с Active равным false.", `s:=0
for _,r:=range rows{if !r.Active{s+=r.Price}}
return s`, func(n int) int { return n + 1 }},
		{"update", "UPDATE", "В модели увеличьте обе активные цены на 3. Найдите новую сумму активных цен.", `for i,r:=range rows{if r.Active{rows[i].Price+=3;sum+=3}}
return sum`, func(n int) int { return 2*n + 10 }},
		{"having", "Порог суммы", "Если сумма активных цен не меньше 20, верните её. Для меньшей суммы верните 0.", `if sum>=20{return sum}
return 0`, func(n int) int { return atLeast(2*n+4, 20) }},
	}},
	"auth": {"total", "Фильтруйте items по Owner до подсчёта. Не используйте чужие цены.", [5]numericTask{
		{"first", "Одна запись", "Верните цену первой записи, если её владелец 1. Иначе верните 0.", `if items[0].Owner==1{return items[0].Price}
return 0`, func(n int) int { return n }},
		{"mean", "Средняя цена", "Найдите целую часть средней цены двух записей владельца 1.", `return total/2`, func(n int) int { return n + 1 }},
		{"limit", "Проверка лимита", "Если сумма цен владельца 1 не меньше 15, верните её. Иначе верните 0.", `if total>=15{return total}
return 0`, func(n int) int { return atLeast(2*n+3, 15) }},
		{"raise", "Повышение цены", "Увеличьте каждую цену владельца 1 на 2 и найдите обновлённую сумму для него.", `for _,a:=range items{if a.Owner==1{total+=2}}
return total`, func(n int) int { return 2*n + 7 }},
		{"remove", "Удаление чужой записи", "Пользователь 1 хочет удалить запись с индексом 1. Если запись чужая, верните сумму двух копий собственного каталога, иначе вычтите её цену из total.", `if items[1].Owner!=1{return 2*total}
return total-items[1].Price`, func(n int) int { return 4*n + 6 }},
	}},
	"middleware": {"handle", "Проверьте, дойдёт ли каждый аргумент до внутренней функции или его отклонит guard.", [5]numericTask{
		{"zero", "Нулевой вход", "Сложите результаты handle для 0, 0 и n.", `return handle(0)+handle(0)+handle(n)`, func(n int) int { return n + 6 }},
		{"offset", "До обработчика", "Перед вызовом handle уменьшите n на 2. Верните ответ, включая код отказа.", `return handle(n-2)`, func(n int) int { return guardReference(n) }},
		{"double", "Удвоение", "Создайте guard для обработчика, удваивающего число. Передайте ему результат handle(n).", `twice:=guard(func(x int)int{return x*2})
return twice(handle(n))`, func(n int) int { return 2*n + 4 }},
		{"sum", "Два запроса", "Сложите результаты handle для n и n+1.", `return handle(n)+handle(n+1)`, func(n int) int { return 2*n + 5 }},
		{"reject", "Не передавать дальше", "Вызовите handle для −1 и n. Вычтите результат первого вызова из второго.", `return handle(n)-handle(-1)`, func(n int) int { return n + 3 }},
	}},
	"testing": {"passed", "Проверьте ожидаемые значения таблицы независимо от next. Индексы столбцов равны 0 и 1.", [5]numericTask{
		{"input", "Входы", "Посчитайте сумму всех входных значений в таблице.", `s:=0
for _,tc:=range cases{s+=tc[0]}
return s`, func(n int) int { return n - 1 }},
		{"outputs", "Ожидания", "Сложите ожидаемые результаты всех трёх примеров.", `s:=0
for _,tc:=range cases{s+=tc[1]}
return s`, func(n int) int { return n + 2 }},
		{"extra", "Ещё один пример", "Добавьте пару n+1 и n+2. Прибавьте к n новое количество успешных проверок.", `tc:=[2]int{n+1,n+2}
if next(tc[0])==tc[1]{passed++}
return n+passed`, func(n int) int { return n + 4 }},
		{"boundary", "Граница", "Оставьте проверки с неотрицательным входом. Удвойте сумму фактических результатов отобранных пар.", `s:=0
for _,tc:=range cases{if tc[0]>=0{s+=2*next(tc[0])}}
return s`, func(n int) int { return 2*n + 4 }},
		{"failures", "Отчёт об ошибках", "Замените ожидание во второй паре числом 5. Посчитайте несовпадения и вычтите их число из удвоенного n.", `cases[1][1]=5
failed:=0
for _,tc:=range cases{if next(tc[0])!=tc[1]{failed++}}
return 2*n-failed`, func(n int) int { return mismatchValue(n) }},
	}},
	"docker": {"limit", "Сначала получите числовой лимит. При расчёте числа контейнеров учитывайте неполную группу.", [5]numericTask{
		{"queue", "Размер буфера", "Один слот занимает 8 байт. Сколько байтов нужно на все слоты одной очереди?", `return limit*8`, func(n int) int { return 8 * n }},
		{"split", "Два процесса", "Разделите лимит между двумя процессами поровну, отбросив остаток. Верните лимит одного процесса.", `return limit/2`, func(n int) int { return n / 2 }},
		{"scale", "Масштабирование", "У контейнера 4 слота. Сколько контейнеров потребуется для всей очереди?", `return (limit+3)/4`, func(n int) int { return (n + 3) / 4 }},
		{"cap", "Предел", "Ограничьте размер очереди сверху числом 10. Верните меньший лимит.", `return min(limit,10)`, func(n int) int { return min(n, 10) }},
		{"config", "Дополнительная настройка", "Добавьте в config ключ EXTRA со строкой 5. Преобразуйте значение через Atoi и прибавьте к limit. При ошибке верните 0.", `config["EXTRA"]="5"
x,e:=strconv.Atoi(config["EXTRA"])
if e!=nil{return 0}
return limit+x`, func(n int) int { return n + 5 }},
	}},
	"backend": {"visible", "Обрабатывайте только опубликованные цены из visible и не включайте черновики в ответ.", [5]numericTask{
		{"average", "Средняя цена", "Сложите опубликованные цены и разделите на число объявлений нацело.", `s:=0
for _,v:=range visible{s+=v}
return s/len(visible)`, func(n int) int { return n + 1 }},
		{"filter", "Фильтр цен", "Сложите цены доступных объявлений стоимостью не меньше 10.", `s:=0
for _,p:=range visible{if p>=10{s+=p}}
return s`, func(n int) int { return atLeast(n, 10) + atLeast(n+2, 10) }},
		{"page", "Вторая страница", "На одной странице одно объявление. Верните цену со второй страницы с учётом доставки за 4.", `return visible[1]+4`, func(n int) int { return n + 6 }},
		{"discount", "Акция", "Снизьте каждую видимую цену на 1. Верните сумму новых цен.", `s:=0
for _,p:=range visible{s+=p-1}
return s`, func(n int) int { return 2 * n }},
		{"publish", "Публикация", "Добавьте ранее скрытое объявление с индексом 1 к visible. Найдите общую стоимость после публикации.", `visible=append(visible,ads[1].Price)
sum:=0
for _,v:=range visible{sum+=v}
return sum`, func(n int) int { return 3*n + 11 }},
	}},
}

func prefixValue(n int) int {
	base := 10
	for i := n; i > 0; i /= 10 {
		base *= 10
	}
	return base + n*10
}

func hexDigits(n int) int {
	place, total := 16, 0
	for n > 0 {
		total += n % 10 * place
		n /= 10
		place *= 16
	}
	return total
}

func atLeast(value, threshold int) int {
	if value >= threshold {
		return value
	}
	return 0
}

func guardReference(n int) int {
	if n < 2 {
		return -1
	}
	return n
}

func mismatchValue(n int) int {
	if n == 4 {
		return 2 * n
	}
	return 2*n - 1
}
