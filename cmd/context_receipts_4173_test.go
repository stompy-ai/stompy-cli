package cmd

import "testing"

func TestStoredReceipt4173(t *testing.T) {
	for _, action := range []string{"lock", "update"} {
		t.Run(action, func(t *testing.T) {
			const receipt = `{"id":7,"topic":"foo","version":"1.0","volatility":"permanent","future":null}`
			out, _, err := runCLI(t, replyJSON(200, receipt), "-o", "json", "-p", "proj", "context", action, "foo", "--content", "yes", "--volatility", "durable")
			if err != nil {
				t.Fatal(err)
			}
			assertAPIJSON(t, out, receipt)
		})
	}
}
