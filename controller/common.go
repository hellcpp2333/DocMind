package controller

import "DocMind/common/code"

type Response struct {
	StatusCode code.Code `json:"status_code"`
	StatusMsg  string    `json:"status_msg,omitempty"`
}

func (r *Response) CodeOf(code code.Code) Response {
	if nil == r {
		r = new(Response)
	}
	r.StatusCode = code
	r.StatusMsg = code.Msg()
	return *r
}

func (r *Response) Success() {
	if r == nil {
		return
	}
	r.StatusCode = code.CodeSuccess
	r.StatusMsg = code.CodeSuccess.Msg()
}
