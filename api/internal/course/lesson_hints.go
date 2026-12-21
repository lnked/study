package course

import "strconv"

// Hint access and disclosure tracking remain in progress.Help. This function
// only localizes a nonempty hint already authorized for the current lesson.
func LessonHint(id string, level int, locale, original string) string {
	if original == "" || level < 1 || level > 3 {
		return original
	}
	index, ok := hintLocales[locale]
	if !ok {
		return original
	}
	key := id + strconv.Itoa(level)
	if _, workshop := hintText[id]; workshop && id != "last" {
		switch level {
		case 1:
			if text := readingNotes[id][locale]; text != "" {
				return text
			}
		case 2:
			key = id
		case 3:
			key = "last"
		}
	}
	if text := hintText[key][index]; text != "" {
		return text
	}
	return original
}

var hintLocales = map[string]int{"en": 0, "es": 1, "pt-BR": 2, "de": 3, "fr": 4, "zh-CN": 5}
var hintText = map[string][6]string{
	"arrays-lab":     {"Read the first number from the original array.", "Lee el primer número del array original.", "Leia o primeiro número do array original.", "Lies die erste Zahl des ursprünglichen Arrays.", "Lisez le premier nombre du tableau initial.", "读取原数组中的第一个数。"},
	"slices-lab":     {"Read the changed element through a.", "Lee el elemento modificado a través de a.", "Leia o elemento alterado por meio de a.", "Lies das geänderte Element über a.", "Lisez l’élément modifié via a.", "通过 a 读取修改后的元素。"},
	"maps-lab":       {"Look up the number of tea packs in stock.", "Busca el número de paquetes de té en stock.", "Consulte a quantidade de pacotes de chá em stock.", "Lies den Bestand der Teepackungen aus stock.", "Cherchez le nombre de paquets de thé dans stock.", "查找 stock 中的茶包数量。"},
	"strings-lab":    {"Measure s in bytes.", "Mide s en bytes.", "Meça s em bytes.", "Bestimme die Länge von s in Bytes.", "Mesurez s en octets.", "计算 s 的字节数。"},
	"pointers-lab":   {"Read value after writing through the pointer.", "Lee value después de escribir mediante el puntero.", "Leia value depois de escrever pelo ponteiro.", "Lies value nach dem Schreiben über den Zeiger.", "Lisez value après l’écriture via le pointeur.", "通过指针写入后读取 value。"},
	"contacts-lab":   {"Use lookup to read Anna’s updated number.", "Usa lookup para consultar el nuevo número de Ana.", "Use lookup para consultar o novo número de Anna.", "Lies Annas neue Nummer mit lookup.", "Utilisez lookup pour lire le nouveau numéro d’Anna.", "用 lookup 查找安娜更新后的号码。"},
	"structs-lab":    {"Find the discounted unit price in sale.", "Busca el precio rebajado en sale.", "Veja o preço com desconto em sale.", "Lies den reduzierten Stückpreis aus sale.", "Cherchez le prix réduit dans sale.", "读取 sale 中的折后单价。"},
	"methods-lab":    {"Read the balance after calling Add.", "Lee el saldo tras llamar a Add.", "Leia o saldo após chamar Add.", "Lies das Guthaben nach Add.", "Lisez le solde après Add.", "调用 Add 后查看余额。"},
	"interfaces-lab": {"Call Cost through the interface.", "Llama a Cost mediante la interfaz.", "Chame Cost pela interface.", "Rufe Cost über das Interface auf.", "Appelez Cost via l’interface.", "通过接口调用 Cost。"},
	"errors-lab":     {"Use the amount only after checking err.", "Usa la cantidad tras comprobar err.", "Use o valor após conferir err.", "Verwende den Betrag nach Prüfung von err.", "Utilisez le montant après avoir vérifié err.", "检查 err 后再使用金额。"},
	"packages-lab":   {"Print the number returned by Atoi.", "Imprime el número devuelto por Atoi.", "Exiba o número retornado por Atoi.", "Gib die Zahl aus Atoi aus.", "Affichez le nombre renvoyé par Atoi.", "打印 Atoi 返回的数字。"},
	"generics-lab":   {"Pass items to Sum.", "Pasa items a Sum.", "Passe items para Sum.", "Übergib items an Sum.", "Passez items à Sum.", "将 items 传给 Sum。"},
	"files-lab":      {"Measure the length of the bytes read.", "Mide la longitud de los bytes leídos.", "Meça a quantidade de bytes lidos.", "Bestimme die Anzahl gelesener Bytes.", "Comptez les octets lus.", "计算读取的字节数。"},
	"json-lab":       {"Read Price from the decoded item.", "Lee Price del objeto decodificado.", "Leia Price do item decodificado.", "Lies Price aus dem dekodierten Eintrag.", "Lisez Price dans l’objet décodé.", "读取解码后对象的 Price 字段。"},
	"time-lab":       {"Count whole seconds in the interval.", "Cuenta los segundos completos del intervalo.", "Conte os segundos inteiros do intervalo.", "Zähle die vollen Sekunden des Intervalls.", "Comptez les secondes entières de l’intervalle.", "统计时间间隔中的整秒数。"},
	"expenses-lab":   {"Read the total for food after grouping.", "Consulta el gasto en comida tras agrupar.", "Consulte o total de alimentação após agrupar.", "Lies die Summe für Lebensmittel nach der Gruppierung.", "Lisez le total alimentaire après regroupement.", "分组后读取食品开支总额。"},
	"goroutines-lab": {"Divide square by n, then add one.", "Divide square entre n y suma uno.", "Divida square por n e some um.", "Teile square durch n und addiere eins.", "Divisez square par n puis ajoutez un.", "将 square 除以 n，再加一。"},
	"channels-lab":   {"Receive the first value sent.", "Recibe el primer valor enviado.", "Receba o primeiro valor enviado.", "Empfange den zuerst gesendeten Wert.", "Recevez la première valeur envoyée.", "接收第一个发出的值。"},
	"sync-lab":       {"Read element zero after Wait.", "Lee el elemento cero tras Wait.", "Leia o elemento zero após Wait.", "Lies Element null nach Wait.", "Lisez l’élément d’indice zéro après Wait.", "在 Wait 之后读取索引为零的元素。"},
	"context-lab":    {"Inspect remaining after handling cancellation.", "Consulta remaining tras gestionar la cancelación.", "Confira remaining após tratar o cancelamento.", "Prüfe remaining nach Bearbeitung des Abbruchs.", "Vérifiez remaining après traitement de l’annulation.", "处理取消后查看 remaining。"},
	"downloader-lab": {"Add only the sizes of successful downloads.", "Suma solo los tamaños de las descargas correctas.", "Some apenas os tamanhos dos downloads concluídos com sucesso.", "Addiere nur Größen erfolgreicher Downloads.", "Additionnez uniquement les tailles des téléchargements réussis.", "只累加成功下载的大小。"},
	"http-lab":       {"Count response body bytes for status 200.", "Cuenta los bytes del cuerpo si el estado es 200.", "Conte os bytes do corpo para o status 200.", "Zähle bei Status 200 die Bytes des Antwortinhalts.", "Comptez les octets du corps si le statut est 200.", "状态码为 200 时统计响应体字节数。"},
	"rest-lab":       {"Look up the updated price of ad 1.", "Busca el precio actualizado del anuncio 1.", "Consulte o preço atualizado do anúncio 1.", "Lies den neuen Preis von Anzeige 1.", "Cherchez le prix actualisé de l’annonce 1.", "查找广告 1 更新后的价格。"},
	"sql-lab":        {"Print the total after filtering.", "Imprime la suma tras filtrar.", "Exiba o total após o filtro.", "Gib die Summe nach dem Filtern aus.", "Affichez le total après filtrage.", "打印筛选后的总额。"},
	"auth-lab":       {"Add prices belonging to owner 1.", "Suma los precios del propietario 1.", "Some os preços do proprietário 1.", "Addiere die Preise von Eigentümer 1.", "Additionnez les prix du propriétaire 1.", "累加所有者 1 的价格。"},
	"middleware-lab": {"Pass n through the guarded handler.", "Pasa n por el manejador protegido.", "Passe n pelo manipulador protegido.", "Übergib n dem geschützten Handler.", "Passez n au gestionnaire protégé.", "把 n 传入受保护的处理函数。"},
	"testing-lab":    {"Add the number of passing cases to n.", "Suma a n el número de pruebas superadas.", "Some a n o número de testes aprovados.", "Addiere die Zahl bestandener Tests zu n.", "Ajoutez à n le nombre de tests réussis.", "将通过的测试数加到 n 上。"},
	"docker-lab":     {"Read the validated queue limit.", "Lee el límite validado de la cola.", "Leia o limite validado da fila.", "Lies die geprüfte Warteschlangengrenze.", "Lisez la limite validée de la file.", "读取验证后的队列上限。"},
	"backend-lab":    {"Find the first price in the published list.", "Busca el primer precio publicado.", "Encontre o primeiro preço publicado.", "Suche den ersten veröffentlichten Preis.", "Trouvez le premier prix publié.", "查找首个已发布的价格。"},
	"last":           {"Trace the arguments passed to fmt.Println.", "Sigue los argumentos que recibe fmt.Println.", "Acompanhe os argumentos de fmt.Println.", "Verfolge die Argumente von fmt.Println.", "Suivez les arguments transmis à fmt.Println.", "跟踪传给 fmt.Println 的参数。"},
	"print-line1":    {"Check capitalization, punctuation and the final newline.", "Revisa mayúsculas, puntuación y salto final.", "Confira maiúsculas, pontuação e quebra final.", "Prüfe Großschreibung, Satzzeichen und Zeilenende.", "Vérifiez majuscules, ponctuation et saut final.", "检查大小写、标点和末尾换行。"},
	"print-line2":    {"Import fmt and call Println in main.", "Importa fmt y llama a Println en main.", "Importe fmt e chame Println em main.", "Importiere fmt und rufe Println in main auf.", "Importez fmt et appelez Println dans main.", "导入 fmt，在 main 里调用 Println。"},
	"print-line3":    {"Use double quotes and a space after the comma.", "Usa comillas dobles y un espacio tras la coma.", "Use aspas duplas e um espaço após a vírgula.", "Nutze doppelte Anführungszeichen und ein Leerzeichen nach dem Komma.", "Mettez des guillemets doubles et une espace après la virgule.", "用双引号，逗号后加空格。"},
	"print-order1":   {"Print the smaller number first on its own line.", "Imprime primero el menor en su propia línea.", "Imprima primeiro o menor em uma linha própria.", "Gib die kleinere Zahl zuerst einzeln aus.", "Affichez d’abord le plus petit nombre sur sa ligne.", "先单独输出较小的数。"},
	"print-order2":   {"Each Println ends a line. Use a second call.", "Cada Println termina una línea. Usa otra llamada.", "Cada Println termina uma linha. Faça outra chamada.", "Jedes Println beendet eine Zeile. Nutze einen zweiten Aufruf.", "Chaque Println termine une ligne. Faites un second appel.", "每个 Println 都会换行，再调用一次。"},
	"print-order3":   {"In main, pass 1 to Println and then 2 to another Println.", "En main, pasa 1 a Println y luego 2 a otro Println.", "Em main, passe 1 a Println e depois 2 a outro Println.", "Übergib in main erst 1 und dann 2 an getrennte Println-Aufrufe.", "Dans main, passez 1 puis 2 à deux appels de Println.", "在 main 中先用 Println 打印 1，再打印 2。"},
	"declare1":       {"Create a variable, change it and only then print it.", "Declara una variable, cámbiala y luego imprímela.", "Declare uma variável, altere e só depois imprima.", "Lege eine Variable an, ändere sie und gib sie erst dann aus.", "Déclarez une variable, modifiez-la puis affichez-la.", "先声明变量，修改后再打印。"},
	"declare2":       {"Use := first and = next.", "Usa primero := y después =.", "Use primeiro := e depois =.", "Nutze erst := und dann =.", "Utilisez d’abord := puis =.", "先用 :=，再用 =。"},
	"declare3":       {"Change n from 5 to 8. Pass n without quotes to Println.", "Cambia n de 5 a 8 y pasa n sin comillas a Println.", "Mude n de 5 para 8 e passe n sem aspas a Println.", "Ändere n von 5 auf 8. Übergib n ohne Anführungszeichen an Println.", "Passez n de 5 à 8 et donnez n sans guillemets à Println.", "将 n 从 5 改成 8，传给 Println 时不要加引号。"},
	"compare1":       {"Compare 3 with 2 and choose a branch.", "Compara 3 con 2 y elige una rama.", "Compare 3 com 2 e escolha um ramo.", "Vergleiche 3 mit 2 und wähle den Zweig.", "Comparez 3 à 2 et choisissez la branche.", "比较 3 和 2，选择分支。"},
	"compare2":       {"Check n > 2 after if. Put the true branch first.", "Comprueba n > 2 tras if. Primero va la rama verdadera.", "Teste n > 2 após if. O ramo verdadeiro vem primeiro.", "Prüfe nach if die Bedingung n > 2. Der wahre Zweig steht zuerst.", "Testez n > 2 après if. La branche vraie vient en premier.", "在 if 后检查 n > 2，真分支写在前面。"},
	"compare3":       {"Set n to 3. Use the first message in if and the second in else.", "Asigna 3 a n. Usa el primer mensaje en if y el segundo en else.", "Defina n como 3. Use a primeira mensagem em if e a segunda em else.", "Setze n auf 3. Nutze die erste Meldung in if und die zweite in else.", "Fixez n à 3. Utilisez le premier message dans if et le second dans else.", "令 n 为 3，在 if 中打印第一条消息，else 中打印第二条。"},
	"loop-sum1":      {"Keep the sum separate from the counter. Print once after the loop.", "Separa la suma del contador e imprime al final.", "Separe a soma do contador e imprima após o laço.", "Trenne Summe und Zähler. Gib erst nach der Schleife aus.", "Séparez somme et compteur. Affichez après la boucle.", "总和与计数器分开，循环结束后打印一次。"},
	"loop-sum2":      {"Start at zero. Visit 1, 2 and 3 inclusive.", "Empieza en cero. Recorre 1, 2 y 3 inclusive.", "Comece em zero. Percorra 1, 2 e 3 inclusive.", "Beginne bei null. Durchlaufe 1, 2 und 3 einschließlich.", "Partez de zéro. Parcourez 1, 2 et 3 inclus.", "从总和零开始，依次遍历 1、2、3。"},
	"loop-sum3":      {"Use i := 1, i <= 3 and i++ in for. Add i to sum with +=.", "Usa i := 1, i <= 3 e i++ en for. Suma i a sum con +=.", "Use i := 1, i <= 3 e i++ no for. Some i a sum com +=.", "Nutze i := 1, i <= 3 und i++ im for. Addiere i mit += zu sum.", "Utilisez i := 1, i <= 3 et i++ dans for. Ajoutez i à sum avec +=.", "for 中用 i := 1、i <= 3 和 i++，用 += 把 i 加到 sum。"},
	"double-value1":  {"Find the argument in main.", "Busca el argumento en main.", "Encontre o argumento em main.", "Suche das Argument in main.", "Repérez l’argument dans main.", "找到 main 中传入的实参。"},
	"double-value2":  {"Substitute the argument for n after return.", "Sustituye n tras return por el argumento.", "Substitua n após return pelo argumento.", "Ersetze n hinter return durch das Argument.", "Remplacez n après return par l’argument.", "把 return 后的 n 替换为实参。"},
	"double-value3":  {"Print the result of double(6).", "Imprime el resultado de double(6).", "Exiba o resultado de double(6).", "Gib das Ergebnis von double(6) aus.", "Affichez le résultat de double(6).", "输出 double(6) 的结果。"},
	"safe-division1": {"Which argument was copied to b?", "¿Qué argumento recibió b?", "Qual argumento foi copiado para b?", "Welches Argument erhält b?", "Quel argument reçoit b ?", "传给 b 的参数是什么？"},
	"safe-division2": {"The b == 0 branch returns an error from errors.New.", "La rama b == 0 devuelve un error de errors.New.", "O ramo b == 0 retorna um erro de errors.New.", "Der Zweig b == 0 gibt einen Fehler aus errors.New zurück.", "La branche b == 0 renvoie une erreur créée par errors.New.", "b == 0 分支返回 errors.New 创建的错误。"},
	"safe-division3": {"Exit main with return after printing err.", "Sal de main con return tras imprimir err.", "Saia de main com return após imprimir err.", "Beende main nach der Ausgabe von err mit return.", "Quittez main avec return après avoir affiché err.", "打印 err 后用 return 退出 main。"},
}
