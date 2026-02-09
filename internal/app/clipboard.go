package app

type Clipboard interface {
	WriteAll(text string) error
}
