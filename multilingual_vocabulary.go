package intent

// Match complete cues for each capability. Pooling individual words across
// translations would give a single request evidence for unrelated actions.
var capabilityCues = map[string]phrases{
	"ocr": newPhrases(
		"\u6587\u5b57を\u62bd\u51fa|\u6587\u5b57を\u8aadみ|\u6587\u5b57を\u8a8d\u8b58|\u6587\u5b57\u8a8d\u8b58|テキストを\u62bd\u51fa|テキストで\u629cき\u51fa|\u6587\u5b57を\u629cき\u51fa|\u6587\u5b57を\u53d6り\u51fa|\u8aadみ\u53d6って",
		"글자를 읽|문자 인식|글자를 인식|글자를 추출|텍스트 추출|텍스트를 추출|글씨를 읽|글자만 뽑",
		"extrae el texto|extraer texto|extraer el texto|lee el texto|saca el texto|sacar el texto|recupera el texto|reconoce las letras|reconoce el texto",
		"extrais le texte|extraire le texte|lis le texte|reconnaissance de texte|récupère le texte",
		"estrai il testo|estrarre il testo|leggi il testo|riconosci il testo|riconosci i caratteri",
		"استخرج النص|استخراج النص|استخرج الكتابة|اقرأ النص|اقرأ الكلمات|تعرف على النص|النص من الصورة",
		"извлеки текст|распознай текст|распознай надпись|прочитай текст|распознавание текста|извлечь текст|распознать текст|считай текст",
	),
	"transcribe": newPhrases(
		"\u6587\u5b57\u8d77こし|\u6587\u5b57に\u8d77こ|\u66f8き\u8d77こ|\u97f3\u58f0をテキスト|\u9332\u97f3をテキスト|\u9332\u97f3を\u6587\u5b57|\u97f3\u58f0を\u6587\u5b57",
		"전사해|받아써|받아쓰기|녹취록|글로 옮|음성 인식|녹음 풀어",
		"transcribir|transcribe|transcripción|audio a texto|grabación a texto|audio en texto",
		"transcris|transcrire|transcrivez|transcription|audio en texte|enregistrement en texte",
		"trascrivi|trascrivere|trascrizione|audio in testo|registrazione in testo",
		"فرغ|تفريغ|حول التسجيل|حول الصوت|حول الملف الصوتي|انسخ التسجيل|اكتب محتوى التسجيل",
		"расшифруй|расшифровать|транскрибируй|транскрипция|аудио в текст|запись в текст|аудиозапись в текст|сделай расшифровку",
	),
	"remove-background": newPhrases(
		"cut the backdrop|cut out the background|remove the backdrop|remove backdrop",
		"\u80cc\u666fを\u6d88|\u80cc\u666fを\u524a\u9664|\u80cc\u666fを\u53d6|\u80cc\u666fを\u900f\u660e|\u80cc\u666fを\u9664\u53bb|\u80cc\u666f\u524a\u9664|\u80cc\u666f\u900f\u904e|\u5207り\u629cいて",
		"배경을 지워|배경을 없애|배경 제거|배경을 제거|배경을 투명|배경 지워|누끼",
		"quita el fondo|quítale el fondo|quitar el fondo|elimina el fondo|eliminar el fondo|borra el fondo|deja el fondo|haz transparente el fondo",
		"supprime le fond|supprimer le fond|retire le fond|enlève le fond|rends le fond|mets un fond transparent|supprime l’arrière-plan|supprimer l’arrière-plan|retire l’arrière-plan|enlève l’arrière-plan|détoure|détourer",
		"rimuovi lo sfondo|rimuovere lo sfondo|togli lo sfondo|elimina lo sfondo|rendi trasparente|rendi lo sfondo trasparente|scontorna",
		"أزل الخلفية|أزل خلفية|احذف الخلفية|احذف خلفية|إزالة الخلفية|امسح الخلفية|اجعل خلفية|اجعل الخلفية",
		"удали фон|убери фон|вырежи фон|удалить фон|убрать фон|сделай фон|фон прозрачным|вырежи объект",
	),
	"generate-image": newPhrases(
		"\u63cfいて|\u63cfきたい|\u753b\u50cfを\u751f\u6210|\u753b\u50cfを\u4f5c|\u753b\u50cf\u751f\u6210|イラストを\u4f5c|\u7d75を\u4f5c|\u7d75にして",
		"그려|이미지 생성|이미지를 생성|그림을 생성|이미지를 만들어|그림을 만들어",
		"dibuja|dibujas|pintas|dibújame|dibujar|pinta|crea una imagen|crear una imagen|genera una imagen|generar una imagen|una ilustración",
		"dessine|dessiner|dessinez|peins|génère une image|générer une image|crée une image|créer une image|une illustration",
		"disegna|disegni|fai un disegno|dipingi|disegnami|disegnare|crea un’immagine|genera un’immagine|generare un’immagine|un’illustrazione",
		"ارسم|ترسم|أنشئ صورة|ولد صورة|اصنع صورة|صمم صورة|توليد صورة|رسم صورة",
		"нарисуй|нарисовать|нарисуйте|изобрази|создай картинку|создай изображение|сгенерируй изображение|сгенерируй картинку",
	),
	"search-documents": newPhrases(
		"\u6587\u66f8を\u691c\u7d22|\u6587\u66f8\u5185|\u6587\u66f8から|\u6587\u66f8で|ローカル\u6587\u66f8|ローカルの\u6587\u66f8|ドキュメント\u5185|ドキュメントから|\u66f8\u985eの\u4e2d|ファイルから|\u8cc7\u6599を\u691c\u7d22",
		"문서에서|문서 검색|문서를 검색|문서함|로컬 문서|파일에서|파일 검색",
		"en mis documentos|en los documentos|en mis archivos|archivos locales|documentos locales|biblioteca local",
		"dans mes documents|dans les documents|dans mes fichiers|fichiers locaux|documents locaux|bibliothèque locale",
		"nei miei documenti|nei documenti|nei miei file|file locali|documenti locali|biblioteca locale",
		"في مستنداتي|في المستندات|في ملفاتي|في الملفات|في الوثائق|المكتبة المحلية",
		"в документах|в моих документах|в локальных документах|в моих файлах|в локальных файлах|по документам|в библиотеке",
	),
	"receipt.add": newPhrases(
		"\u5bb6\u8a08\u7c3f|\u4ee3を\u8a18\u9332|\u652f\u51fa|レシート|\u9818\u53ce\u66f8|\u7d4c\u8cbbを\u8a18\u9332|\u51fa\u8cbb",
		"가계부|지출|영수증|경비를 기록|소비 내역",
		"to my expenses|gasto|gastos|recibo|recibos|registra la compra|anota la compra",
		"dépense|dépenses|reçu|reçus|note de frais",
		"spesa|spese|scontrino|ricevuta|ricevute",
		"مصروف|المصروف|مصاريف|المصاريف|نفقات|نفقة|إيصال|الإيصال|الفاتورة",
		"расход|расходы|трату|траты|чек|чеки|затраты",
	),
	"sheets.prepare": newPhrases(
		"\u8a08\u7b97して|\u8a08\u7b97したい|を\u8a08\u7b97|\u96fb\u5353|\u6599\u91d1を\u6bd4\u8f03|\u4fa1\u683cを\u6bd4\u8f03",
		"계산해|계산기|계산 좀|가격 비교|비용 비교",
		"calcula|calcular|calculadora|compara los precios|compara precios",
		"calcule|calculer|calculatrice|compare les prix",
		"calcola|calcolare|calcolatrice|confronta i prezzi",
		"احسب|حاسبة|الحاسبة|قارن أسعار|قارن الأسعار",
		"рассчитай|посчитай|вычисли|калькулятор|сравни цены|рассчитать|посчитать",
	),
	"review.addQuestion": newPhrases(
		"\u65e5\u672c\u8a9eの\u5358\u8a9e|\u65e5\u672c\u8a9eの\u8a9e\u5f59|\u65e5\u672c\u8a9eのカード|\u65e5\u672c\u8a9eを\u5fa9\u7fd2|\u65e5\u672c\u8a9eの\u5fa9\u7fd2",
		"일본어 단어|일본어 어휘|일본어 카드|일본어 복습|일본어를 복습",
		"vocabulario japonés|vocabulario de japonés|palabras en japonés|tarjetas de japonés|repasar japonés",
		"vocabulaire japonais|mots japonais|cartes de japonais|réviser le japonais",
		"vocabolario giapponese|vocaboli giapponesi|parole giapponesi|termini giapponesi|ripassare il giapponese",
		"المفردات اليابانية|الكلمات اليابانية|مفردات اليابانية|كلمات يابانية|كلمات اللغة اليابانية",
		"японские слова|японскую лексику|карточки по японскому|повторить японский|японских слов",
	),
	"schedule.prepare": newPhrases(
		"カレンダーに|\u4e88\u5b9aに\u8ffd\u52a0|\u4f1a\u8b70を\u8a2d\u5b9a|회의 일정|일정을 잡|캘린더에",
		"programa una reunión|a mi calendario|planifie une réunion|à mon calendrier|programma una riunione|al calendario",
		"موعد اجتماع|إلى التقويم|запланируй встречу|в календарь",
	),
	"inbox.add": newPhrases(
		"\u5f8cで\u8aadむ|ブックマーク|나중에 읽|읽기 목록",
		"leer más tarde|lista de lectura|lire plus tard|liste de lecture|leggere dopo|leggerlo dopo|leggere più tardi|lista di lettura",
		"للقراءة لاحقا|قائمة القراءة|прочитать позже|список для чтения",
	),
}

// An instruction to convert something to text only identifies a tool
// when the source distinguishes an image from a recording.
var toText = newPhrases("テキストに\u5909\u63db|텍스트로 변환|텍스트로 바꿔|a texto|en texto|en texte|in testo|إلى نص|كنص|в текст")
var imageSource = newPhrases("\u753b\u50cf|\u5199\u771f|スクリーンショット|사진|이미지|스크린샷|그림|foto|imagen|photo|image|immagine|صورة|الصورة|لقطة الشاشة|фото|изображение")
var recordingSource = newPhrases("\u97f3\u58f0|\u9332\u97f3|インタビュー|오디오|녹음|음성|인터뷰|audio|grabación|entrevista|nota de voz|conversación|enregistrement|interview|registrazione|intervista|التسجيل|تسجيل|الصوت|المحاضرة|الرسالة الصوتية|الحوار|المقابلة|مقابلة|аудио|запись")
var documentSearch = newPhrases("\u691c\u7d22|\u63a2し|\u63a2す|검색|찾아|찾기|busca|buscar|cherche|chercher|cerca|cercare|ابحث|найди|ищи")

func matchesCapability(id, query string) bool {
	switch id {
	case "ocr":
		if toText.matches(query) && imageSource.matches(query) {
			return true
		}
	case "transcribe":
		if toText.matches(query) && recordingSource.matches(query) {
			return true
		}
	case "remove-background":
		if backgroundFree.matches(query) {
			return !generatingImage(query) && editRequests.matches(query)
		}
	case "search-documents":
		// A document can be the source of text extraction, not a search request.
		if !documentSearch.matches(query) && matchesCapability("ocr", query) {
			return false
		}
	}
	return capabilityCues[id].matches(query)
}
