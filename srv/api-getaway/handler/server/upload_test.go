package server

import (
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
	"testing"
)

func TestUpload(t *testing.T) {
	url := "http://127.0.0.1:8080/upload"

	payload := strings.NewReader("-----011000010111000001101001\r\nContent-Disposition: form-data; name=\"address\"\r\n\r\nC:\\Users\\ZhuanZ\\Pictures\\网站建设方案书.png\r\n-----011000010111000001101001--\r\n\r\n")

	req, _ := http.NewRequest("POST", url, payload)

	req.Header.Add("token", "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3NzAwOTMyNzUsImlhdCI6MTc3MDA4OTY3NSwidXNlcklkIjoiMiJ9.nkehlR-FjY2AnpYUmyKId__gIl311g17u8HHuTfljZM")
	req.Header.Add("content-type", "multipart/form-data; boundary=---011000010111000001101001")

	res, _ := http.DefaultClient.Do(req)

	defer res.Body.Close()
	body, _ := ioutil.ReadAll(res.Body)

	fmt.Println(res)
	fmt.Println(string(body))
}
