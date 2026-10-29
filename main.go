package main

import (
  "crypto/tls"
  "encoding/json"
  "fmt"
  "net/http"
  "os"
  "regexp"
  "strings"
)

func main(){
  // ignore self signed certificates
  http.DefaultTransport.(*http.Transport).TLSClientConfig = &tls.Config{InsecureSkipVerify: true}

  if len(os.Args) < 2 {
    os.Exit(1)
  }

	// default
  method := "GET"
  jsonCheck := ""
  args := os.Args[1:]
  url := string(args[0])

	// check arguments
  for i := 1; i < len(args); i++ {
    switch args[i] {
    case "-I":
		case "-i":
      method = "HEAD"
    case "-j":
      if i+1 >= len(args) {
        fail("localhealth: -j requires a property name")
      }
      jsonCheck = args[i+1]
      i++
    }
  }

	// check input
  if method == "HEAD" && jsonCheck != "" {
    fail("localhealth: -j can't be combined with -I (HEAD has no body)")
  }
  if ok, _ := regexp.MatchString(`^(?i)http(s|)://127.0.0.1:\d+/(\S+|)$`, url); !ok {
    fail("localhealth: url invalid! Must be in format http://127.0.0.1:3000/")
  }

	// make http[s] request
  req, err := http.NewRequest(method, url, nil)
  if err != nil {
    fail(fmt.Sprintf("http.NewRequest: %s", err))
  }
  resp, err := http.DefaultClient.Do(req)
  if err != nil {
    fail(fmt.Sprintf("http.Do: %s", err))
  }
  defer resp.Body.Close()

  if resp.StatusCode != 200 {
    fail(fmt.Sprintf("status code != 200: %d", resp.StatusCode))
  }

  if jsonCheck != "" {
		// check json payload
    checkJSON(resp, jsonCheck)
  }

  os.Exit(0)
}

func checkJSON(resp *http.Response, check string) {
  path, want, hasWant := strings.Cut(check, "=")

  var payload interface{}
  if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
    fail(fmt.Sprintf("json decode: %s", err))
  }

  current := payload
  for _, key := range strings.Split(path, ".") {
    obj, ok := current.(map[string]interface{})
    if !ok {
      fail(fmt.Sprintf("json property %q not found", path))
    }
    current, ok = obj[key]
    if !ok {
      fail(fmt.Sprintf("json property %q not found", path))
    }
  }

  if hasWant {
    if got := fmt.Sprint(current); got != want {
      fail(fmt.Sprintf("json property %q = %q, expected %q", path, got, want))
    }
  }
}

func fail(msg string){
  fmt.Fprintf(os.Stderr, "%s\n", msg)
  os.Exit(1)
}