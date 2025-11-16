package headers

type Headers map[string]string

var rn = []byte("\r\n")

func (h Headers) Parse(data []byte) (n int, done bool, err error) {

}

func NewHeaders() {

}
