package urlmodels

import "net/url"

func Host(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return u.Hostname()
}

func WithUser(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	u.User = url.UserPassword("a", "b")
	u.Path = "/x"
	return u.String() + url.QueryEscape(u.User.Username())
}
