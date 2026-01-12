package request

import (
	"errors"
	"fmt"
	"io"
	"strings"
)


type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

type parserState string
const (
	StateInit parserState = "init"
	StateDone parserState = "done"
)

type Request struct {
	RequestLine RequestLine
	state parserState
}

func newRequest() *Request{
	return &Request{
		state: StateInit,
	}
}

var SEPARATOR = "\r\n"
var ERROR_MALFORMED_REQUEST_LINE = fmt.Errorf("malformed request line")
var ERROR_UNSUPPORTED_HTTP_METHOD = fmt.Errorf("unsupported http version")

func parseRequestLine(b string) (*RequestLine, int, error) {
	idx := strings.Index(b, SEPARATOR)

	if idx == -1 {
		return nil, b, nil
	}

	startline := b[:idx]
	restOfMsg := b[idx+len(SEPARATOR):]

	parts := strings.Split(startline, " ")
	if len(parts) != 3 {
		return nil, restOfMsg, ERROR_MALFORMED_REQUEST_LINE
	}

	rl := &RequestLine{
		Method:        parts[0],
		RequestTarget: parts[1],
		HttpVersion:   parts[2],
	}

	httpParts := strings.Split(parts[2], "/")
	if len(httpParts) != 2 || httpsParts[0] != "HTTP" || httpParts[1] != "1.1"{
		return nil, restOfMsg, ERROR_MALFORMED_REQUEST_LINE
	}

	return rl, restOfMsg, nil
}

func (r *Request) parse(data []byte) (int, error){
	
}

func (r *Request) done() bool {
	return r.state == StateDone
}

func RequestFromReader(reader io.Reader) (*Request, error) {

	request := newRequest()

	buf := make([]bytes, 1024)
	bufIdx := 0

	for !request.done(){
		n, err := reader.Read(buff[bufIdx:])
		if err != nil {
			return nil, err
		}

		readN, err := request.parse(buf[:bufIdx + n])
		if err != nil{
			return nil, err
		}
	}

	if err != nil {
		return nil, errors.Join(fmt.Errorf("unable to io.RealAll"), err)
	}

	str := strign(data)

	rl , _ , err := parseRequestLine(str)

	return &Request{
		RequestLine: *rl,
	}, err
}
