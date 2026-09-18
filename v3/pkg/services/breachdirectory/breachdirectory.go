/*
Copyright © 2023 github.com/alpkeskin
*/
package breachdirectory

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/alpkeskin/mosint/v3/internal/config"
	"github.com/alpkeskin/mosint/v3/internal/spinner"
	"github.com/fatih/color"
)

type BreachDirectory struct {
	Response BreachDirectoryResponse
	Err      string
}

// defaultMaxResults caps printing when the config predates
// breach_directory_max_results; a common address matches thousands of rows.
const defaultMaxResults = 20

type BreachDirectoryResponse struct {
	Success bool `json:"success"`
	Found   int  `json:"found"`
	Result  []struct {
		// The API sends "hash_password" on entries that carry a password and
		// "has_password" on those that do not, never both, so detecting one
		// requires reading either name.
		HashPassword bool   `json:"hash_password"`
		HasPassword  bool   `json:"has_password"`
		Sources      string `json:"sources"`
		Password     string `json:"password,omitempty"`
		Sha1         string `json:"sha1,omitempty"`
		Hash         string `json:"hash,omitempty"`
	} `json:"result"`
}

func New() *BreachDirectory {
	return &BreachDirectory{}
}

func (b *BreachDirectory) Lookup(email string) {
	spinner := spinner.New("Breached Password Searching")
	spinner.Start()

	key := config.Cfg.Services.BreachDirectoryApiKey
	if strings.EqualFold(key, "") {
		b.fail(spinner, "BreachDirectory Api Key is empty")
		return
	}

	url := fmt.Sprintf("https://breachdirectory.p.rapidapi.com/?func=auto&term=%s", email)

	req, err := http.NewRequest("GET", url, nil)

	if err != nil {
		b.fail(spinner, err.Error())
		return
	}

	req.Header.Add("x-rapidapi-host", "breachdirectory.p.rapidapi.com")
	req.Header.Add("x-rapidapi-key", key)

	client := &http.Client{}
	resp, err := client.Do(req)

	if err != nil {
		b.fail(spinner, err.Error())
		return
	}

	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)

	if err != nil {
		b.fail(spinner, err.Error())
		return
	}

	if resp.StatusCode != http.StatusOK {
		var apiErr struct {
			Message string `json:"message"`
		}
		json.Unmarshal(body, &apiErr)

		reason := apiErr.Message
		if strings.EqualFold(reason, "") {
			reason = resp.Status
		}

		b.fail(spinner, reason)
		return
	}

	var response BreachDirectoryResponse
	err = json.Unmarshal(body, &response)

	if err != nil {
		b.fail(spinner, err.Error())
		return
	}

	b.Response = response
	spinner.Stop()
}

func (b *BreachDirectory) fail(spinner *spinner.Spinner, message string) {
	b.Err = message
	spinner.StopFailMessage(message)
	spinner.StopFail()
}

func (b *BreachDirectory) Print() {
	key := config.Cfg.Services.BreachDirectoryApiKey
	if strings.EqualFold(key, "") {
		return
	}

	if !b.Response.Success {
		reason := b.Err
		if strings.EqualFold(reason, "") {
			reason = "no results returned"
		}
		fmt.Println(color.RedString("[!]"), "BreachDirectory lookup failed:", reason)
		return
	}

	max := config.Cfg.Settings.BreachDirectoryMaxResults
	if max <= 0 {
		max = defaultMaxResults
	}

	fmt.Println("[*] Breached Sources and Passwords")
	for n, v := range b.Response.Result {
		if n >= max {
			fmt.Printf("%s %d more result(s) not shown; raise breach_directory_max_results to see them\n",
				color.YellowString("[!]"), len(b.Response.Result)-n)
			break
		}

		fmt.Println(color.GreenString("[+]"), v.Sources)
		if v.HashPassword || v.HasPassword {
			fmt.Println("[*] Password")
			fmt.Println(color.GreenString("[+]"), v.Password)
			fmt.Println(color.GreenString("[+]"), v.Sha1)
			fmt.Println(color.GreenString("[+]"), v.Hash)
		} else {
			fmt.Println(color.RedString("[!]"), "Password Not Found")
		}
	}
}
