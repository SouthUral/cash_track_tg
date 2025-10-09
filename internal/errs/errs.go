package errs

type LoadConfErr struct {
	msg string
}

func (r LoadConfErr) Error() string {
	return r.msg
}

func LoadConf(msg string) error {
	return LoadConfErr{msg: msg}
}
