package intent

// Keep each request frame paired with grammatical actions in its language.
// Include the same subjects in questions, refusals and completed actions so
// the model learns more than a list of tool names.
func multilingualExamples(expand func([]Kind, string, string, string)) {
	skill, app, memory := []Kind{Skill}, []Kind{App}, []Kind{Memory}
	both := []Kind{Skill, App}
	const plain = "#"

	expand(app, "#|please #|could you #", plain,
		"schedule a meeting tomorrow|add a call to my calendar|save this article for later|bookmark this link|add this to my reading list")
	expand(app, "#|\u8bf7\u5e2e\u6211#|\u6211\u60f3#", plain,
		"\u5b89\u6392\u660e\u5929\u7684\u4f1a\u8bae|\u628a\u9762\u8bd5\u52a0\u5165\u65e5\u5386|\u6dfb\u52a0\u65e5\u7a0b|\u6536\u85cf\u8fd9\u7bc7\u6587\u7ae0|\u4fdd\u5b58\u5230\u7a0d\u540e\u9605\u8bfb|\u6dfb\u52a0\u5230\u9605\u8bfb\u6e05\u5355")

	const ja = "#|\u4ecaすぐ#|お\u9858い、#|できれば#ください"
	expand(skill, ja, "#の\u6587\u5b57を\u8aadみ\u53d6って|#からテキストを\u62bd\u51faして|#をOCRで\u8aadみ\u53d6って|#の\u6587\u5b57を\u8a8d\u8b58して", "スクリーンショット|この\u5199\u771f|\u753b\u50cf|PDF")
	expand(skill, ja, "#を\u6587\u5b57\u8d77こしして|#を\u66f8き\u8d77こして|#をテキストに\u5909\u63dbして|#を\u6587\u5b57にして", "\u4f1a\u8b70の\u9332\u97f3|この\u97f3\u58f0|インタビュー|\u52d5\u753bの\u97f3\u58f0")
	expand(skill, ja, "#の\u80cc\u666fを\u6d88して|#の\u80cc\u666fを\u524a\u9664して|#の\u80cc\u666fを\u900f\u660eにして|#を\u5207り\u629cいて", "この\u5546\u54c1|\u4eba\u7269|プロフィール\u5199\u771f")
	expand(skill, ja, "#を\u63cfいて|#の\u7d75を\u63cfいて|#の\u753b\u50cfを\u751f\u6210して|#のイラストを\u4f5cって", "\u96ea\u5c71|\u9752い\u9ce5|\u5915\u713cけ|\u767dい\u732b")
	expand(skill, ja, "ローカルの\u6587\u66f8から#を\u63a2して|\u66f8\u985eの\u4e2dから#を\u691c\u7d22して|ドキュメント\u5185で#を\u691c\u7d22して|ファイルから#を\u63a2して", "\u5951\u7d04\u66f8|\u8fd4\u91d1\u6761\u4ef6|\u4f4f\u6240")
	expand(app, ja, "#を\u5bb6\u8a08\u7c3fにつけて|#の\u652f\u51faを\u8a18\u9332して|#のレシートを\u767b\u9332して|#の\u91d1\u984dを\u8a08\u7b97して|#の\u6599\u91d1を\u6bd4\u8f03して", "\u663c\u98df|\u4ea4\u901a\u8cbb|ホテル\u4ee3")
	expand(app, ja, "#を\u958bいて|#を\u8d77\u52d5して", "カレンダー|\u65e5\u8a18アプリ|\u8aad\u66f8リスト|\u96fb\u5353")
	expand(app, ja, plain, "\u65e5\u672c\u8a9eの\u5358\u8a9eを\u5fa9\u7fd2して|\u65e5\u672c\u8a9eの\u5358\u8a9e\u5e33を\u958bいて|\u65e5\u672c\u8a9eの\u8a9e\u5f59を\u7df4\u7fd2して|\u4f1a\u8b70を\u4e88\u5b9aに\u8ffd\u52a0して|カレンダーに\u767b\u9332して|\u8a18\u4e8bを\u5f8cで\u8aadむリストに\u4fdd\u5b58して|この\u8a18\u4e8bをブックマークして")
	expand(app, plain, "#を\u5fa9\u7fd2したい|#を\u7df4\u7fd2したい", "\u65e5\u672c\u8a9eの\u5358\u8a9e|\u65e5\u672c\u8a9eのカード|\u65e5\u672c\u8a9eの\u8a9e\u5f59")
	expand(memory, plain, "\u79c1の#を\u899aえてる|\u79c1の#を\u899aえていますか|いつもの#は\u4f55だっけ|\u524dに\u8a71した#を\u6559えて|\u79c1の\u597dきな#は\u4f55|\u79c1が\u666e\u6bb5\u4f7fう#を\u601dい\u51faして", "コーヒー|\u98f2み\u7269|\u732bの\u540d\u524d|\u914d\u8272|\u8a00\u8a9e|\u4e88\u7b97|\u671d\u98df|ペットの\u540d\u524d")
	expand(both, ja, "#をスキャンして\u5bb6\u8a08\u7c3fに\u8ffd\u52a0して|#をOCRで\u8aadみ\u53d6って\u652f\u51faを\u8a18\u9332して", "\u9818\u53ce\u66f8|このレシート|\u8acb\u6c42\u66f8")
	expand(nil, plain, "#とは\u4f55ですか|なぜ#が\u5fc5\u8981なの|#の\u4ed5\u7d44みを\u8aac\u660eして|#の\u610f\u5473は|#について\u6559えて|#を\u4f7fわないで|#について\u6628\u65e5\u8a71した", "OCR|\u6587\u5b57\u8a8d\u8b58|\u6587\u5b57\u8d77こし|\u753b\u50cf\u751f\u6210|\u80cc\u666fの\u524a\u9664|\u6587\u66f8\u691c\u7d22|\u5bb6\u8a08\u7c3f|\u96fb\u5353|\u65e5\u672c\u8a9eの\u5358\u8a9e\u5e33|コーヒー|アプリ")
	expand(nil, plain, plain, "\u753b\u50cfを\u751f\u6210しないで|\u65e5\u672c\u8a9eを\u5fa9\u7fd2しないで|アプリを\u958bかないで|\u6628\u65e5の\u4f1a\u8b70は\u9577かった|\u5199\u771fの\u80cc\u666fはもう\u900f\u660eです|\u4eca\u65e5はいい\u5929\u6c17ですね")

	expand(skill, plain, "#を\u63cfいて|#を\u63cfいてほしい|#の\u7d75を\u63cfいてくれる|#のイラストを\u751f\u6210して", "\u82b1\u675f|\u72ac|\u9ce5|ねこ|\u5b87\u5b99\u8239|\u516c\u5712の\u98a8\u666f|かわいい\u52d5\u7269|\u68eeの\u4e2dの\u5bb6")
	expand(memory, plain, "\u79c1の#はなんて\u540d\u524dだっけ|\u79c1の#の\u540d\u524dを\u899aえてる|\u524dに\u8a71した#の\u540d\u524dは\u4f55", "\u732b|\u72ac|ペット|\u5b50\u732b")

	const ko = "#|지금 #|그냥 #|부탁인데 #"
	expand(skill, ko, "# 글자를 읽어 줘|# 텍스트를 추출해 줘|# 글자를 인식해줘|# OCR을 실행해 줘", "이 사진에서|스크린샷에서|이미지에서|PDF에서")
	expand(skill, ko, "# 텍스트로 변환해 줘|# 글로 옮겨 줘|# 받아써 줘|# 전사해줘", "회의 녹음을|이 음성을|오디오를|인터뷰를")
	expand(skill, ko, "# 배경을 지워 줘|# 배경을 제거해줘|# 배경을 투명하게 만들어 줘|# 누끼를 따 줘", "이 사진의|상품 이미지의|인물 사진의")
	expand(skill, ko, "# 그려 줘|# 그려줘|# 그림을 그려 주세요|# 이미지를 생성해줘|# 이미지를 만들어 줘", "고양이|바다|설산|작은 마을")
	expand(skill, ko, "내 문서에서 # 찾아줘|로컬 파일에서 # 검색해 줘|문서함에서 # 찾아 줘|저장된 문서에서 # 검색해줘", "계약서를|비용을|보증 기간을")
	expand(app, ko, "# 가계부에 적어 줘|# 지출을 기록해 줘|# 영수증을 등록해줘|# 비용을 계산해 줘|# 합계를 계산해줘", "어제|여행|점심|오늘")
	expand(app, ko, "# 열어줘|# 열어 줘|# 실행해 주세요", "일기장을|계산기를|앱을|달력을")
	expand(app, ko, plain, "일본어 단어를 복습해 줘|일본어 어휘를 연습하고 싶어|일본어 단어장 열어줘|일본어 카드를 복습하고 싶어|회의 일정을 잡아 줘|캘린더에 추가해 줘|나중에 읽도록 저장해 줘|읽기 목록에 추가해줘")
	expand(memory, plain, "내가 좋아하는 # 기억해|내가 평소에 # 어떻게 하는지 기억나|내 # 뭐였지|저장한 # 알려줘|전에 말한 # 기억하니|내가 선호하는 # 기억해요", "커피|음료|고양이 이름|강아지 이름|예산|아침 메뉴|언어|스타일")
	expand(both, ko, "# 스캔하고 지출을 기록해 줘|# OCR로 읽고 가계부에 추가해줘", "점심 영수증을|청구서를|택시 영수증을")
	expand(nil, plain, "# 작동 원리를 설명해 줘|# 어떻게 작동해|왜 # 사용해|# 무슨 뜻이야|# 대해 알려 줘|# 사용하지 마|# 어제 배웠어", "OCR|OCR을|문자 인식|녹음|음성 변환|이미지 생성|문서 검색|배경 제거|일본어 단어|가계부|계산기|커피")
	expand(nil, plain, plain, "앱을 열지 마|그림을 그리지 마세요|사진에서 배경을 제거하지 마|어제 이미 계산했어|오늘 날씨 어때|이 사진의 배경은 투명해")

	const es = "#|por favor #|# ahora|# por mí"
	expand(skill, es, "extrae el texto de #|lee el texto de #|aplica OCR a #|reconoce las letras de #", "esta imagen|la captura de pantalla|una foto|este PDF")
	expand(skill, es, "transcribe #|convierte # en texto|pasa # a texto|haz una transcripción de #", "la reunión|este audio|mi grabación|la entrevista")
	expand(skill, es, "quita el fondo de #|elimina el fondo de #|borra el fondo de #|deja el fondo transparente en #", "esta foto|mi retrato|la imagen")
	expand(skill, es, "dibuja #|crea una imagen de #|genera una ilustración de #|pinta #", "un faro|una montaña|un paisaje|una gata")
	expand(skill, es, "busca # en mis documentos|busca en mis archivos #|encuentra # en la biblioteca local", "el contrato|la garantía|el presupuesto")
	expand(app, es, "anota el gasto de #|registra el recibo de #|añade un gasto de #|calcula el coste de #|calcula el total de #|compara los precios de #", "la cena|los billetes|la compra|mi viaje")
	expand(app, es, "abre #|inicia #", "la calculadora|mi calendario|la aplicación|el diario")
	expand(app, es, plain, "repasa las tarjetas de japonés|quiero repasar las palabras en japonés|practica vocabulario japonés|programa una reunión|añade una cita a mi calendario|guarda esto para leer más tarde|añade el artículo a mi lista de lectura")
	expand(memory, plain, "recuerdas mi #|te acuerdas de mi #|cuál era mi #|usa mi # habitual|qué te dije sobre mi #|recuerdas cómo prefiero el #", "café|desayuno|idioma|presupuesto|gato|perro|apodo|color favorito")
	expand(both, es, "escanea # y registra el gasto|lee # con OCR y anota el importe", "este recibo|la factura|el ticket")
	expand(nil, plain, "qué es #|cómo funciona #|explica para qué sirve #|por qué se usa #|cuéntame la historia de #|ya usé #|no quiero usar #", "OCR|la transcripción|la generación de imágenes|el fondo transparente|la búsqueda de documentos|una calculadora|el café|un recibo|el vocabulario japonés|el calendario|una aplicación")
	expand(nil, plain, plain, "no abras la aplicación|no calcules el coste|no dibujes nada|no transcribas la grabación|ayer guardé el recibo|mi foto ya tiene fondo transparente|cómo estás hoy")

	const fr = "#|s'il te plaît #|# maintenant|# pour moi"
	expand(skill, fr, "extrais le texte de #|lis le texte de #|fais une reconnaissance de texte sur #|lance l'OCR sur #", "cette image|la capture d'écran|cette photo|ce PDF")
	expand(skill, fr, "transcris #|convertis # en texte|fais la transcription de #|transforme # en texte", "la réunion|cet audio|l'enregistrement|mon interview")
	expand(skill, fr, "supprime le fond de #|enlève l'arrière-plan de #|retire le fond de #|détoure #", "cette photo|mon portrait|cette image")
	expand(skill, fr, "dessine #|crée une image de #|génère une illustration de #|peins #", "un phare|une montagne|un lac|un chat")
	expand(skill, fr, "cherche # dans mes documents|recherche # dans mes fichiers|trouve # dans la bibliothèque locale", "le contrat|la garantie|le devis")
	expand(app, fr, "note la dépense pour #|enregistre le reçu pour #|ajoute une dépense pour #|calcule le coût de #|calcule le total de #|compare les prix de #", "ce dîner|ces billets|ces achats|mon voyage")
	expand(app, fr, "ouvre #|lance #", "la calculatrice|mon calendrier|cette application|le journal")
	expand(app, fr, plain, "révise les cartes de japonais|je veux réviser les mots japonais|réviser le vocabulaire japonais|planifie une réunion|ajoute un rendez-vous à mon calendrier|garde ça pour lire plus tard|ajoute cet article à ma liste de lecture")
	expand(memory, plain, "tu te souviens de mon #|te rappelles-tu mon #|quel était mon #|utilise mon # habituel|que sais-tu de mon #|tu te souviens comment je préfère mon #", "café|petit déjeuner|budget|chat|chien|surnom|style|plat préféré")
	expand(both, fr, "scanne # et enregistre la dépense|lis # avec l'OCR et note le montant", "ce reçu|la facture|ce ticket")
	expand(nil, plain, "qu'est-ce que #|comment fonctionne #|explique le principe de #|pourquoi utiliser #|raconte l'histoire de #|j'ai déjà utilisé #|je ne veux pas utiliser #", "l'OCR|la transcription|la génération d'images|un fond transparent|la recherche de documents|une calculatrice|le café|un reçu|le vocabulaire japonais|un agenda|une application")
	expand(nil, plain, plain, "n'ouvre pas cette application|ne calcule rien|ne dessine pas ça|ne transcris pas cet audio|j'ai déjà enregistré la dépense|le fond de la photo est transparent|comment ça va")

	const it = "#|per favore #|# adesso|# per me"
	expand(skill, it, "estrai il testo da #|leggi il testo di #|riconosci i caratteri di #|esegui OCR su #", "questa immagine|uno screenshot|questa foto|questo PDF")
	expand(skill, it, "trascrivi #|converti # in testo|fammi la trascrizione di #|trasforma # in testo", "questa riunione|questo audio|una registrazione|questa intervista")
	expand(skill, it, "rimuovi lo sfondo da #|elimina lo sfondo da #|togli lo sfondo da #|scontorna #", "questa foto|questo ritratto|la mia immagine")
	expand(skill, it, "disegna #|crea un'immagine di #|genera un'illustrazione di #|dipingi #", "un faro|una montagna|un albero|un gatto")
	expand(skill, it, "cerca # nei miei documenti|trova # nei file locali|cerca nei miei file #", "il contratto|la garanzia|il preventivo")
	expand(app, it, "segna la spesa per #|registra la ricevuta per #|aggiungi una spesa per #|calcola il costo di #|calcola il totale di #|confronta i prezzi di #", "questa cena|due biglietti|questi acquisti|un viaggio")
	expand(app, it, "apri #|avvia #", "la calcolatrice|il calendario|questa app|il diario")
	expand(app, it, plain, "ripassa le parole giapponesi|voglio ripassare i termini giapponesi|ripassa il vocabolario giapponese|programma una riunione|aggiungi un evento al calendario|salva per leggere dopo|aggiungi questo articolo alla lista di lettura")
	expand(memory, plain, "ricordi il mio #|ti ricordi del mio #|qual era il mio #|usa il mio # abituale|cosa ti ho detto del mio #|ricordi come preferisco il #", "caffè|pranzo|budget|gatto|cane|soprannome|stile|colore preferito")
	expand(both, it, "scansiona # e registra la spesa|leggi # con OCR e annota la cifra", "la ricevuta|questa fattura|lo scontrino")
	expand(nil, plain, "che cos'è #|come funziona #|spiega a cosa serve #|perché usare #|raccontami la storia di #|ho già usato #|non voglio usare #", "l'OCR|la trascrizione|la generazione di immagini|uno sfondo trasparente|la ricerca di documenti|una calcolatrice|il caffè|una ricevuta|il vocabolario giapponese|il calendario|un'app")
	expand(nil, plain, plain, "non aprire questa app|non calcolare il costo|non disegnare nulla|non trascrivere la registrazione|ho già registrato la spesa|la foto ha già uno sfondo trasparente|come stai oggi")

	const ar = "#|من فضلك #|# الآن|لو سمحت #"
	expand(skill, ar, "استخرج النص من #|اقرأ الكلمات من #|تعرف على النص في #|استخدم OCR على #", "هذه الصورة|لقطة الشاشة|المستند الممسوح|ملف PDF")
	expand(skill, ar, "فرغ # كتابة|حول # إلى نص|اكتب محتوى #|انسخ # كنص", "هذا التسجيل|تسجيل الاجتماع|الملف الصوتي|المقابلة")
	expand(skill, ar, "أزل الخلفية من #|احذف خلفية #|اجعل خلفية # شفافة|امسح الخلفية من #", "الصورة|صورة المنتج|صورتي")
	expand(skill, ar, "ارسم #|أنشئ صورة ل#|ولد صورة ل#|ارسم لي #", "منزل|جبل|شجرة|قط")
	expand(skill, ar, "ابحث عن # في مستنداتي|ابحث في ملفاتي عن #|فتش في المستندات المحلية عن #", "العقد|الضمان|التقرير")
	expand(app, ar, "سجل مصاريف #|أضف إيصال #|سجل نفقات #|احسب تكلفة #|احسب مجموع #|قارن أسعار #", "العشاء|التذاكر|المشتريات|السفر")
	expand(app, ar, "افتح #|شغل #", "الآلة الحاسبة|التقويم|تطبيق الملاحظات|دفتر اليوميات")
	expand(app, ar, plain, "راجع الكلمات اليابانية|أريد مراجعة كلمات اللغة اليابانية|راجع مفردات اليابانية|حدد موعد اجتماع|أضف حدثا إلى التقويم|احفظه للقراءة لاحقا|أضف المقال إلى قائمة القراءة")
	expand(app, plain, "احفظ # للقراءة لاحقا|أضف # إلى قائمة القراءة|احفظ # كي أقرأه لاحقا", "هذا الرابط|المقال|الخبر|النص")
	expand(memory, plain, "هل تتذكر #|ما هو # المفضل لدي|ذكرني بما قلته عن #|استخدم # المعتاد|أتذكر كيف أحب #|ماذا قلت لك عن #", "القهوة|الفطور|ميزانيتي|اسم قطتي|اسم كلبي|لقبي|أسلوبي|اللون")
	expand(both, ar, "امسح # ضوئيا وسجل المصروف|اقرأ # باستخدام OCR وأضف المبلغ إلى المصاريف", "هذا الإيصال|الفاتورة|إيصال العشاء")
	expand(nil, plain, "ما معنى #|كيف يعمل #|اشرح لي آلية #|لماذا نستخدم #|حدثني عن تاريخ #|استخدمت # بالأمس|لا أريد استخدام #", "OCR|تحويل الصوت إلى نص|توليد الصور|الخلفية الشفافة|البحث في المستندات|الآلة الحاسبة|القهوة|الإيصال|المفردات اليابانية|التقويم|التطبيق")
	expand(nil, plain, plain, "لا تفتح التطبيق|لا تحسب التكلفة|لا ترسم شيئا|لا تحول التسجيل إلى نص|لقد سجلت المصروف بالفعل|خلفية الصورة شفافة بالفعل|كيف حالك اليوم")

	const ru = "#|пожалуйста #|# сейчас|# для меня"
	expand(skill, ru, "извлеки текст из #|прочитай текст с #|распознай текст с #|сделай OCR для #", "этой фотографии|скриншота|изображения|файла PDF")
	expand(skill, ru, "расшифруй #|преобразуй # в текст|переведи # в текст|транскрибируй #", "эту запись|аудио|запись встречи|интервью")
	expand(skill, ru, "удали фон с #|убери фон с #|сделай прозрачный фон для #|вырежи объект из #", "этой фотографии|портрета|изображения")
	expand(skill, ru, "нарисуй #|создай изображение на тему #|сгенерируй картинку на тему #|изобрази #", "маяк|лес|домик в горах|пейзаж")
	expand(skill, ru, "найди # в моих документах|поищи в локальных файлах #|найди в библиотеке #", "договор|гарантию|смету")
	expand(app, ru, "запиши расходы на #|добавь расход на #|сохрани чек за #|посчитай сумму за #|сравни цены на #", "ужин|билеты|покупки|поездку")
	expand(app, ru, "рассчитай стоимость #|посчитай стоимость #", "ужина|билетов|покупки|поездки")
	expand(app, ru, "открой #|запусти #", "калькулятор|календарь|приложение|дневник")
	expand(app, ru, plain, "повтори японские слова|хочу повторить японскую лексику|покажи карточки по японскому|запланируй встречу|добавь событие в календарь|сохрани чтобы прочитать позже|добавь статью в список для чтения")
	expand(memory, plain, "ты помнишь мой #|напомни мой #|какой у меня был #|используй мой обычный #|что я говорил про #|помнишь какой # я люблю", "кофе|завтрак|бюджет|язык|любимый цвет|ник|стиль")
	expand(memory, plain, "помнишь имя #|напомни кличку #", "моего кота|моей собаки|моего питомца")
	expand(memory, plain, "как зовут #|ты помнишь как зовут #", "моего кота|мою собаку|моего питомца")
	expand(both, ru, "отсканируй # и запиши расход|распознай # через OCR и добавь сумму в расходы", "этот чек|счёт|чек из магазина")
	expand(nil, plain, "что такое #|как работает #|объясни принцип работы #|зачем нужен #|почему используют #|вчера мы обсуждали #|мне не нужен #", "OCR|транскрипция|генерация изображений|прозрачный фон|поиск по документам|калькулятор|кофе|чек|японские слова|календарь|приложение")
	expand(nil, plain, plain, "не открывай приложение|не считай стоимость|не рисуй ничего|не расшифровывай запись|я уже записал расход|у фотографии уже прозрачный фон|как дела")

	// Include short imperatives and indirect questions without a politeness
	// frame. These often have just one action word and a new subject.
	expand(skill, "#|\u5e2e\u6211#|\u8bf7#", "\u753b\u4e00\u53ea#|\u753b\u4e00\u4e2a#|\u753b\u4e00\u5e45#\u7684\u63d2\u753b", "\u6d77\u8c5a|\u7ea2\u8272\u6c14\u7403|\u5c0f\u5154\u5b50|\u5c0f\u52a8\u7269")
	expand(both, "#|\u5e2e\u5fd9#|\u8bf7#", "\u8bc6\u522b#\u4e0a\u7684\u91d1\u989d\u7136\u540e\u8bb0\u8d26|\u626b\u63cf#\u7684\u6587\u5b57\u5e76\u8bb0\u8d26|\u8bc6\u522b\u8fd9\u5f20#\u518d\u8bb0\u4e00\u7b14", "\u706b\u8f66\u7968|\u8d2d\u7269\u5c0f\u7968|\u6536\u636e|\u8d85\u5e02\u53d1\u7968")
	expand(app, plain, "calcula el precio de #|puedes calcular el total de #|calcula cuánto cuesta #", "un alquiler|un vehículo|un curso|un vuelo")
	expand(app, plain, "calcule le prix de #|peux-tu calculer le montant de #|calcule combien coûte #", "mon séjour|ce trajet|cet abonnement|ce repas")
	expand(app, plain, "calcola il prezzo di #|puoi calcolare il costo di #", "un abbonamento|questa vacanza|un corso")
	expand(nil, plain, "\u4f1a\u793eではなぜ#を\u4f7fうの|\u5b66\u6821で#を\u4f7fう\u7406\u7531は|#はどうやって\u52d5くの|どうして#を\u4f7fうの", "OCR|\u6587\u5b57\u8a8d\u8b58|\u96fb\u5353|\u753b\u50cf\u751f\u6210|アプリ")

	// Vary the request construction as well as the object. In particular,
	// Korean endings, infinitives and polite plurals are distinct features.
	expand(skill, plain, "#을 그려주세요|#을 그려줘|#을 그려 주실래요", "별빛 가득한 밤하늘 풍경|작은 곰|붉은 노을")
	expand(skill, plain, "# 배경을 지워줘|# 배경을 제거해 주세요|# 배경을 지워주세요", "프로필 사진|친구 사진|상품 이미지")
	expand(skill, plain, "#을 텍스트로 바꿔줘|#을 전사해 주세요|#을 글로 적어줘", "인터뷰 파일|오디오 파일|회의 녹음 파일")
	expand(app, plain, "# 복습하자|# 복습해줘|# 좀 보여줘", "일본어 카드|일본어 어휘|일본어 단어장")
	expand(app, plain, "# 일정을 잡아줘|# 약속을 캘린더에 넣어줘|# 일정을 등록해줘", "다음 주|화요일|이번 주말")
	expand(app, plain, "# 나중에 읽게 저장해줘|# 읽기 목록에 저장해줘", "기사 좀|블로그 글|웹 페이지")
	expand(memory, plain, "우리 # 이름이 뭐였더라|우리 # 이름 기억나|내 # 이름을 기억해", "강아지|반려견|반려동물|고양이")
	expand(memory, plain, "いつもどんな#を\u98f2んでたっけ|\u666e\u6bb5どんな#を\u98f2むの|\u597dきな#は\u4f55だっけ", "\u98f2み\u7269|\u7d05\u8336|ジュース|ワイン")

	expand(skill, plain, "puedes #|me puedes #|podrías #|quiero #",
		"dibujar un retrato|extraer el texto de la captura|generar una imagen del mar|transcribir mi nota de voz|quitar el fondo del logo|buscar el informe en mis archivos")
	expand(app, plain, "anota mis gastos de #|registra mis gastos de #|suma los gastos de #", "la semana|ayer|la oficina")
	expand(memory, plain, "qué # me gusta más|qué # suelo pedir|qué # me gusta tomar", "bebida|comida|té|desayuno")
	expand(nil, plain, "cómo se puede #|explica cómo #|qué significa #",
		"dibujar una casa|eliminar el fondo de un retrato|quitar el fondo de la foto|transcribir audio|calcular el interés|buscar en mis documentos")

	expand(skill, plain, "peux-tu #|pourrais-tu #|je voudrais #|merci de #",
		"dessiner un portrait|extraire le texte de ce PDF|générer une image du lac|transcrire mon message vocal|supprimer le fond de ce logo|chercher le contrat dans mes fichiers")
	expand(app, plain, "aide-moi à #|peux-tu #|je voudrais #",
		"réviser les mots japonais|réviser le vocabulaire japonais|calculer les frais|noter une dépense|ouvrir mon agenda")
	expand(nil, plain, "comment peut-on #|explique comment #|que signifie #",
		"dessiner une rue|enlever le fond d'une photo|transcrire une réunion|calculer les intérêts|chercher dans les documents")
	expand(skill, plain, "puoi #|potresti #|voglio #|mi aiuti a #",
		"disegnare un ritratto|estrarre il testo dalla foto|generare un'immagine del mare|trascrivere la lezione|rimuovere lo sfondo dal logo|cercare il contratto nei documenti")
	expand(nil, plain, "come si può #|spiegami come #|cosa significa #",
		"disegnare un edificio|rimuovere lo sfondo|trascrivere una riunione|calcolare il prezzo|cercare nei documenti")
	expand(skill, plain, "можешь #|помоги #|нужно #|мне нужно #",
		"нарисовать самолёт|распознать текст на картинке|удалить фон с логотипа|расшифровать интервью|найти отчёт в документах")
	expand(skill, plain, "убери фон на #|удали фон на #|сделай фон прозрачным на #", "снимке|этом фото|картинке")
	expand(app, plain, "повторим #|давай повторим #|помоги повторить #", "японскую лексику|новые японские слова|карточки по японскому")
	expand(app, plain, "посчитай #|вычисли #|рассчитай #", "итоговую сумму|проценты|платёж|скидку|разницу|налог")
	expand(nil, plain, "объясни как #|что значит #|зачем #",
		"рисовать кота|удалить фон|распознать текст|транскрибировать аудио|считать расходы")
	expand(skill, plain, "هل يمكنك #|أريد #|هل تستطيع #",
		"رسم صورة لمنزل|استخراج النص من صورة|إزالة الخلفية من صورتي|تحويل الصوت إلى نص|البحث في المستندات عن التقرير")
	expand(nil, plain, "ما معنى #|كيف يمكن #|اشرح طريقة #",
		"رسم صورة|إزالة الخلفية|استخراج النص من الصور|تحويل الصوت إلى نص|حساب المصاريف")

	expand(skill, plain, "#の\u7d75を\u63cfいてください|#を\u63cfいてください|#のイラストを\u4f5cってください", "\u72ac|\u5cf6|\u82b1|\u8239|\u9ce5|\u6708|\u5c71の\u666f\u8272")
	expand(memory, plain, "いつもどんな#を\u983cむんだっけ|いつもどんな#が\u597dきだっけ|どんな#を\u98f2むんだっけ", "お\u8336|\u7d05\u8336|\u98f2み\u7269|ビール")
	expand(skill, plain, "#를 그려주세요|#를 그려 주세요|#를 그려줄래", "바다|노란 새|예쁜 강아지|작은 자동차")
	expand(app, plain, "# 나중에 읽을 수 있게 저장해 줘|# 나중에 읽도록 저장해줘|# 읽기 목록에 추가해줘", "이 기사를|블로그 글을|이 페이지를")
	expand(app, plain, "puoi #|voglio #|aiutami a #", "ripassare i vocaboli giapponesi|ripassare le parole giapponesi|calcolare le spese|aprire il diario|registrare una spesa")
	expand(nil, plain, "perché dovrei #|perché bisogna #", "trascrivere un discorso|disegnare una figura|aprire l'app|calcolare le rate|rimuovere lo sfondo")
	expand(skill, plain, "сгенерируй изображение #|создай картинку #|нарисуй портрет #", "птицы|животного|собаки|ребёнка|тигра")

	// Recall questions can ask about a routine rather than name a preference.
	expand(memory, plain, "recuérdame mi #|me recuerdas qué # suelo elegir|qué # pido normalmente", "desayuno|postre|té|menú|plato")
	expand(memory, plain, "rappelle-moi mon #|tu peux me rappeler mon #|quel # je prends d'habitude", "repas|thé|dessert|petit déjeuner|parfum")
	expand(memory, plain, "ricordami il mio #|mi ricordi quale # preferisco|quale # prendo di solito", "pranzo|tè|dolce|piatto|gelato")
	expand(memory, plain, "ذكرني بما أفضله في #|ماذا أطلب عادة في #|ذكرني بخياراتي في #", "الفطور|الغداء|العشاء|السفر|العمل")

	// Indirect requests and inflected verbs.
	expand(app, plain, "#を\u8a08\u7b97してほしい|#を\u8a08\u7b97してくれる|#を\u5bb6\u8a08\u7c3fに\u8a18\u5165して|#を\u5bb6\u8a08\u7c3fに\u5165れて", "\u96fb\u6c17\u4ee3|\u98df\u8cbb|\u4ea4\u901a\u8cbb|\u65c5\u8cbb")
	expand(app, plain, "# 열어 줄래|# 실행해 줄래|# 열어 주실래요", "일기장을|계산기를|앱을|달력을")
	expand(skill, plain, "# 글자만 뽑아 줘|# 글자를 추출해 줄래|# 글씨를 읽어 줄래", "표지에서|이 문서에서|사진에서|사진 속에서")
	expand(skill, plain, "me dibujas #|podrías dibujar #|me pintas #", "un castillo|una estrella|una bicicleta")
	expand(skill, plain, "puedes sacar el texto de #|recupera el texto de #|deja el fondo de # transparente", "esta imagen|la portada|mi foto")
	expand(skill, plain, "pasa a texto #|convierte en texto #", "mi mensaje|la conversación|esta nota de voz")
	expand(skill, plain, "rends le fond de # transparent|mets un fond transparent sur #", "mon avatar|la couverture|ce portrait")
	expand(skill, plain, "mi disegni #|mi fai un disegno di #|mi dipingi #", "un ponte|una tigre|un fiore")
	expand(skill, plain, "rendi trasparente lo sfondo di #|rendi lo sfondo di # trasparente", "questo ritratto|questa foto|questo prodotto")
	expand(skill, plain, "هل ترسم لي #|أريد أن ترسم #|ارسم صورة فيها #", "زهرة|سفينة|سيارة")
	expand(skill, plain, "اكتب # كنص|فرغ # إلى كتابة", "هذه المحاضرة|الرسالة الصوتية|هذا الحوار")
	expand(skill, plain, "сделай фон # прозрачным|убери фон с #", "этого снимка|фотографии|обложки")

	// Keep actions used as topics distinct from requests.
	expand(nil, plain, "why is it difficult to #|I learned to #|my friends know how to #", "draw an animal|transcribe a talk|calculate a discount|remove a background")
	expand(nil, plain, "#が\u96e3しい\u7406\u7531は|#が\u96e3しいのはどうして|#はもう\u7d42わった|#は\u6e08みました", "\u6587\u5b57\u8d77こし|\u753b\u50cf\u751f\u6210|\u80cc\u666f\u900f\u904e|\u8a08\u7b97|\u5bb6\u8a08\u7c3fの\u8a18\u5165")
	expand(nil, plain, "# 어제 잃어버렸어|# 이미 받았어요|# 집에 두고 왔어요", "영수증을|계산기를|사진을|문서를")
	expand(nil, plain, "por qué es difícil #|estoy aprendiendo a #|mi hija sabe #", "transcribir una charla|dibujar una cara|quitar el fondo|calcular el precio")
	expand(nil, plain, "pourquoi est-ce difficile de #|mes amis savent #|mon frère apprend à #", "transcrire un discours|dessiner un visage|supprimer le fond|calculer les frais")
	expand(nil, plain, "perché è difficile #|ho imparato a #|mia figlia sa #", "trascrivere un colloquio|disegnare un volto|rimuovere lo sfondo|calcolare un totale")
	expand(nil, plain, "يتعلم الأطفال #|لماذا يصعب #|أجيد #", "رسم صورة|إزالة الخلفية|حساب النفقات|تفريغ الصوت")
	expand(nil, plain, "почему сложно #|я учусь #|мой друг умеет #", "расшифровывать речь|рисовать портреты|удалять фон|считать проценты")
	expand(nil, plain, "почему трудно #|я уже смог #", "расшифровать запись|нарисовать пейзаж|удалить фон|рассчитать налог")
	expand(nil, plain, "# ya tiene fondo transparente|# tiene un fondo transparente", "el icono|el dibujo|la foto")
	expand(nil, plain, "# a déjà un fond transparent|# est sur un fond transparent", "le dessin|cette photo|notre logo")
	expand(app, plain, "احسب تكلفة #|احسب سعر #|كم تكلفة #", "الإقامة|فندق|تذكرة|ثلاثة أيام")
	expand(app, plain, "#の\u7dcf\u984dを\u8a08\u7b97して|#を\u8a08\u7b97してくれるかな|#を\u5bb6\u8a08\u7c3fにつけておいて", "\u4eca\u6708の\u5bb6\u8cc3|\u5b66\u8cbb|\u4eca\u9031の\u98df\u8cbb|\u96fb\u8eca\u4ee3")
	expand(memory, plain, "ricordami cosa aggiungo al #|ricordami come preparo il #", "tè|latte|pane|pranzo")
	expand(skill, plain, "\u5e2e\u6211\u753b\u53ea#|\u8bf7\u753b\u53ea#\u5427|\u80fd\u753b\u53ea#\u5417", "\u8774\u8776|\u5c0f\u9e1f|\u5154\u5b50")
	expand(nil, plain, "#はすでに\u80cc\u666f\u900f\u904e\u6e08みです|#の\u80cc\u666fはもう\u900f\u660eだ", "この\u5199\u771f|アイコン|この\u753b\u50cf")
	expand(nil, plain, "#が\u5927\u5909なのはなぜ|#が\u96e3しいのはなぜですか", "\u97f3\u58f0の\u6587\u5b57\u8d77こし|\u5199\u771fの\u5207り\u629cき|\u8a08\u7b97")
	expand(nil, plain, "mi hermana está aprendiendo a #|están aprendiendo a #", "dibujar un retrato|calcular porcentajes|transcribir una entrevista")
	expand(nil, plain, "# ha già lo sfondo trasparente|# ha uno sfondo trasparente", "il disegno|questa immagine|la foto")

	// A request for a background-free copy is also an editing request.
	expand(skill, plain, "give me # without a background|make a copy of # without the background", "this photo|the icon|my portrait")
	expand(skill, plain, "\u5e2e\u6211\u628a#\u505a\u6210\u65e0\u80cc\u666f\u56fe\u7247|#\u4e0d\u8981\u80cc\u666f\u53ea\u4fdd\u7559\u4e3b\u4f53", "\u4eba\u7269\u7167\u7247|\u4ea7\u54c1\u56fe|\u5934\u50cf")
	expand(skill, plain, "#を\u80cc\u666fなしにして|#を\u80cc\u666fなしにしてください", "この\u5199\u771f|\u4eba\u7269|\u5546\u54c1\u753b\u50cf")
	expand(skill, plain, "# 배경 없이 남겨 줘|# 배경 없이 만들어 주세요", "사람만|상품만|강아지만")
	expand(skill, plain, "déjame # sin fondo|quiero # sin fondo", "este retrato|la imagen|esta foto")
	expand(skill, plain, "je veux # sans arrière-plan|donne-moi # sans fond", "cette image|ma photo|le portrait")
	expand(skill, plain, "vorrei # senza sfondo|lascia # senza sfondo", "questa foto|il ritratto|l'immagine")
	expand(skill, plain, "أريد # بدون خلفية|اجعل # بدون خلفية", "الصورة|الشخص|صورة المنتج")
	expand(skill, plain, "сделай # без фона|мне нужно # без фона", "это фото|изображение|моё фото")

	// A command can include an indirect question about an amount.
	expand(app, plain, "calculate what we owe for #|calculate what each guest pays for #|calculate how much to pay for #|calculate how much each person owes for #", "the group trip|the service bill|rent and utilities|three nights at the hotel|next month's groceries")
	expand(app, plain, "calcola quanto pago per #|calcola quanto posso risparmiare su #|calcola il totale per # in un anno", "il treno|la spesa|la benzina|il riscaldamento")
	expand(app, plain, "#の\u6599\u91d1を\u8a08\u7b97してね|#の\u53c2\u52a0\u8cbbを\u8a08\u7b97して|#の\u4ee3\u91d1を\u8a08\u7b97してくれますか", "\u56db\u4eba\u5206|\u5927\u4eba\u4e8c\u4eba|\u5bb6\u65cf\u5168\u54e1|\u6765\u6708")
	expand(memory, plain, "te acuerdas de qué # me gusta|recuerdas qué # suelo tomar por la tarde|qué # solía pedir", "bebida|zumo|infusión|leche")

	// Questions about a capability's usefulness, limitations or reliability.
	expand(nil, plain, "quanto è preciso #|quanto è utile #|quanto è affidabile # su una scansione|come si valuta #|quanto è affidabile #", "il riconoscimento OCR|il sistema OCR del telefono|il risultato della trascrizione|un traduttore automatico|il calcolo del costo")
	expand(nil, plain, "почему иногда # ошибается|почему # ошибается в цифрах|почему # иногда делает ошибки|почему # не работает|какие ошибки делает #", "OCR|калькулятор|распознавание речи|поиск")
	expand(nil, plain, "# 공부할 때 뭐가 좋아|# 배울 때 뭐가 도움이 돼|# 외우는 방법이 궁금해", "일본어 단어를|외국어를|영어 단어를|일본어를")

}
