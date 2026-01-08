package internal

type Parser interface {
	Parse() (Coverage, error)
}
