package appinspect

import "fmt"

// Tags selects which AppInspect checks run. Empty fields are not sent.
type Tags struct {
	Included string
	Excluded string
}

func (t Tags) form() map[string]string {
	form := make(map[string]string)
	if t.Included != "" {
		form["included_tags"] = t.Included
	}
	if t.Excluded != "" {
		form["excluded_tags"] = t.Excluded
	}
	return form
}

// Status is the state of a validation request.
type Status struct {
	RequestID string `json:"request_id"`
	Status    string `json:"status"`
	Info      Info   `json:"info"`

	Raw []byte `json:"-"` // the API's reply, for printing
}

// Info counts the checks of a finished validation by outcome.
type Info struct {
	Error         int `json:"error"`
	Failure       int `json:"failure"`
	Warning       int `json:"warning"`
	ManualCheck   int `json:"manual_check"`
	FutureFailure int `json:"future_failure"`
	Success       int `json:"success"`
	NotApplicable int `json:"not_applicable"`
	Skipped       int `json:"skipped"`
}

// HasIssues reports whether the validation produced errors or failures.
func (i Info) HasIssues() bool {
	return i.Error > 0 || i.Failure > 0
}

// String summarises the outcome, the checks that need attention first.
func (i Info) String() string {
	return fmt.Sprintf("%d errors, %d failures, %d warnings, %d manual checks, %d future failures; %d passed, %d not applicable, %d skipped",
		i.Error, i.Failure, i.Warning, i.ManualCheck, i.FutureFailure, i.Success, i.NotApplicable, i.Skipped)
}

// Report is the JSON validation report.
type Report struct {
	Reports []struct {
		Groups []struct {
			Checks []Check `json:"checks"`
		} `json:"groups"`
	} `json:"reports"`
}

// Check is the result of a single AppInspect check.
type Check struct {
	Name     string `json:"name"`
	Result   string `json:"result"`
	Messages []struct {
		Message string `json:"message"`
	} `json:"messages"`
}

// Failures returns the checks of the first report, the only one AppInspect
// produces for a single package, that ended in a failure or an error.
func (r *Report) Failures() []Check {
	if len(r.Reports) == 0 {
		return nil
	}
	var failed []Check
	for _, group := range r.Reports[0].Groups {
		for _, check := range group.Checks {
			if check.Result == "failure" || check.Result == "error" {
				failed = append(failed, check)
			}
		}
	}
	return failed
}
