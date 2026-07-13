package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path"

	"go.uber.org/zap"
)

type DnsRecord struct {
	Type  string `json:"type"`
	Name  string `json:"name"`
	Value string `json:"value"`
	TTL   int32  `json:"ttl,omitempty"`
}

type DNSRecordRequest struct {
	Record DnsRecord `json:"record"`
}

type ResponseBody struct {
	Status            int32  `json:"status"`
	StatusDescription string `json:"status_description"`
}

var apiKey []byte
var logger *zap.SugaredLogger

func do_request(url string, method string, record DnsRecord) error {
	// Form the body payload
	r := DNSRecordRequest{record}
	payload, _ := json.Marshal(r)

	logger.Infow("Performing request", "url", url, "method", method, "payload", r)

	// Build the request
	client := &http.Client{}
	req, err := http.NewRequest(method, url, bytes.NewBuffer(payload))

	if err != nil {
		logger.Errorw("Error creating request", "error", err)
		return err
	}
	req.Header.Add("Accept", "application/json")
	req.Header.Add("User-Agent", "truenas-mijn-host-dns-go")
	req.Header.Add("API-Key", string(apiKey))
	req.Header.Add("Content-Type", "application/json")

	// Perform the request
	res, err := client.Do(req)
	if err != nil {
		logger.Errorw("Error performing request", "error", err)
		return err
	}
	defer res.Body.Close()

	// Read the response
	body, err := io.ReadAll(res.Body)
	if err != nil {
		logger.Errorw("Error reading response", "error", err)
		return err
	}

	var resp ResponseBody
	err = json.Unmarshal(body, &resp)
	if err != nil {
		logger.Errorw("Error parsing response", "error", err, "response", string(body))
		return err
	}

	// Return result
	if resp.Status == 200 {
		logger.Infow("OK Response", "body", resp)
		return nil
	} else {
		logger.Errorw("Error Response", "body", resp)
		return errors.New("return code " + string(resp.Status))
	}

}

func unset_record(host string, name string, value string) error {
	url := "https://mijn.host/api/v2/domains/" + host + "/dns"
	return do_request(url, "DELETE", DnsRecord{Type: "TXT", Name: name, Value: value})
}

func set_record(host string, name string, value string) error {
	url := "https://mijn.host/api/v2/domains/" + host + "/dns"
	return do_request(url, "PATCH", DnsRecord{Type: "TXT", Name: name, Value: value, TTL: 60})
}

func main() {
	home, _ := os.UserHomeDir()

	// Configure logger
	c := zap.NewProductionConfig()
	c.OutputPaths = []string{"stdout", path.Join(home, "mijn-host-dns.log")}
	z, _ := c.Build()
	defer z.Sync()
	logger = z.Sugar()

	// Check arguments
	if len(os.Args) < 5 {
		logger.Errorw("Unexpected number of inputs", "inputs", os.Args)
		os.Exit(-1)
	}
	// Read API key
	var err error
	apiKey, err = os.ReadFile(path.Join(home, "/.mijn-host-api-key"))
	if err != nil {
		logger.Errorw("Error reading API-key", "error", err)
		os.Exit(-2)
	}

	// Call the relevant set or unset method
	switch os.Args[1] {
	case "set":
		err = set_record(os.Args[2], os.Args[3], os.Args[4])
	case "unset":
		err = unset_record(os.Args[2], os.Args[3], os.Args[4])
	}

	if err != nil {
		os.Exit(-3)
	}

}
