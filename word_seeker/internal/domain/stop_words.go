package domain

var StopWords = map[string]map[string]bool{
	"english": {
		"a": true, "about": true, "above": true, "after": true, "again": true,
		"against": true, "all": true, "am": true, "an": true, "and": true,
		"any": true, "are": true, "aren't": true, "as": true, "at": true,

		"be": true, "because": true, "been": true, "before": true,
		"being": true, "below": true, "between": true, "both": true,
		"but": true, "by": true,

		"can": true, "cannot": true, "could": true, "couldn't": true,

		"did": true, "didn't": true, "do": true, "does": true,
		"doesn't": true, "doing": true, "don't": true, "down": true,
		"during": true,

		"each": true,

		"few": true, "for": true, "from": true, "further": true,

		"had": true, "hadn't": true, "has": true, "hasn't": true,
		"have": true, "haven't": true, "having": true,

		"he": true, "he'd": true, "he'll": true, "he's": true,
		"her": true, "here": true, "here's": true, "hers": true,
		"herself": true, "him": true, "himself": true, "his": true,
		"how": true, "how's": true,

		"i": true, "i'd": true, "i'll": true, "i'm": true, "i've": true,
		"if": true, "in": true, "into": true, "is": true,
		"isn't": true, "it": true, "it's": true, "its": true,
		"itself": true,

		"just": true,

		"let's": true,

		"me": true, "more": true, "most": true, "mustn't": true,
		"my": true, "myself": true,

		"no": true, "nor": true, "not": true, "of": true,
		"off": true, "on": true, "once": true, "only": true,
		"or": true, "other": true, "ought": true,
		"our": true, "ours": true, "ourselves": true,
		"out": true, "over": true, "own": true,

		"same": true, "shan't": true, "she": true,
		"she'd": true, "she'll": true, "she's": true,
		"should": true, "shouldn't": true,
		"so": true, "some": true, "such": true,

		"than": true, "that": true, "that's": true,
		"the": true, "their": true, "theirs": true,
		"them": true, "themselves": true,
		"then": true, "there": true, "there's": true,
		"these": true, "they": true, "they'd": true,
		"they'll": true, "they're": true, "they've": true,
		"this": true, "those": true, "through": true,
		"to": true, "too": true,

		"under": true, "until": true, "up": true,

		"very": true,

		"was": true, "wasn't": true, "we": true,
		"we'd": true, "we'll": true, "we're": true, "we've": true,
		"were": true, "weren't": true,
		"what": true, "what's": true,
		"when": true, "when's": true,
		"where": true, "where's": true,
		"which": true, "while": true,
		"who": true, "who's": true,
		"whom": true,
		"why": true, "why's": true,
		"with": true, "won't": true,
		"would": true, "wouldn't": true,

		"you": true, "you'd": true, "you'll": true,
		"you're": true, "you've": true,
		"your": true, "yours": true,
		"yourself": true, "yourselves": true,
	},

	"russian": {
		"а": true, "без": true, "более": true, "больше": true,
		"будет": true, "будто": true,
		"бы": true, "был": true, "была": true,
		"были": true, "было": true, "быть": true,

		"в": true, "вам": true, "вас": true,
		"весь": true, "во": true, "вот": true,
		"все": true, "всего": true, "всех": true,
		"всю": true, "вы": true,

		"где": true, "да": true, "даже": true,
		"для": true, "до": true,

		"его": true, "ее": true, "если": true,
		"есть": true, "еще": true,

		"же": true, "за": true, "здесь": true,

		"и": true, "из": true, "или": true,
		"им": true, "их": true,

		"к": true, "как": true, "ко": true,
		"когда": true, "кто": true,

		"ли": true, "либо": true,

		"мне": true, "может": true, "мы": true,

		"на": true, "над": true, "надо": true,
		"наконец": true, "нас": true,
		"не": true, "него": true, "нее": true,
		"нет": true, "ни": true, "них": true,
		"но": true, "ну": true,

		"о": true, "об": true, "однако": true,
		"он": true, "она": true, "они": true,
		"оно": true, "от": true, "очень": true,

		"по": true, "под": true, "при": true,
		"про": true,

		"раз": true,

		"с": true, "со": true,
		"сво": true, "своего": true,
		"своей": true, "свои": true,
		"свой": true, "себе": true,
		"себя": true,

		"сейчас": true,

		"так": true, "также": true,
		"такой": true, "там": true,
		"те": true, "тем": true,
		"то": true, "того": true,
		"тоже": true, "только": true,
		"том": true, "тот": true,
		"ты": true,

		"у": true, "уже": true,

		"хотя": true,

		"чего": true, "чей": true,
		"чем": true, "что": true,
		"чтобы": true, "чья": true,
		"чьи": true,

		"эта": true, "эти": true,
		"это": true,

		"я": true,
	},
}