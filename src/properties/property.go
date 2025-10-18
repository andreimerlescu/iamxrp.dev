package properties

type Properties struct {
}

type Token struct {
	Currency Currency
}

type Currency struct {
	Code   string
	Limit  string
	Issuer string
}
