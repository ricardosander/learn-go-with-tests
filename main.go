package main

import "fmt"

const (
	languageFrench     = "French"
	languageSpanish    = "Spanish"
	languagePortuguese = "Portuguese"

	frenchHelloPrefix     = "Bonjour"
	spanishHelloPrefix    = "Hola"
	englishHelloPrefix    = "Hello"
	portugueseHelloPrefix = "Olá"

	defaultGreeingName = "World"
)

func Hello(name string, language string) string {
	if name == "" {
		name = defaultGreeingName
	}
	helloPrefix := selectPrefix(language)
	return fmt.Sprintf("%s, %s!", helloPrefix, name)
}

func selectPrefix(language string) (prefix string) {
	switch language {
	case languageSpanish:
		prefix = spanishHelloPrefix
	case languageFrench:
		prefix = frenchHelloPrefix
	case languagePortuguese:
		prefix = portugueseHelloPrefix
	default:
		prefix = englishHelloPrefix
	}

	return
}

func main() {
	fmt.Println(Hello("world", ""))
}
