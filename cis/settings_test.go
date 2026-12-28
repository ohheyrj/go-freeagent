package cis

import (
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

func settingsClient(t *testing.T, wantBody string, status int, body string) *freeagent.Client {
	t.Helper()
	calls := 0
	t.Cleanup(func() {
		if calls != 1 {
			t.Errorf("made %d requests, want 1", calls)
		}
	})
	return &freeagent.Client{HTTPClient: &http.Client{Transport: testutil.Transport(func(req *http.Request) (*http.Response, error) {
		calls++
		if req.Method != http.MethodPut || req.URL.String() != freeagent.DefaultBaseURL+"/cis_settings" || req.Body == nil {
			t.Fatalf("unexpected request: %s %s", req.Method, req.URL)
		}
		got, err := io.ReadAll(req.Body)
		if err != nil {
			t.Fatal(err)
		}
		if strings.TrimSpace(string(got)) != wantBody {
			t.Errorf("payload = %s, want %s", got, wantBody)
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}}
}

func TestGetSettings(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
		want Settings
	}{
		{"both registrations",
			`{"contractor_details":{"reporting_starts_on":"2024-05-06","paye_ni_period":"Monthly"},
			"subcontractor_details":{"cis_deduction_rates":["cis_gross","cis_standard","cis_higher"],
			"prior_deductions":{"start_date":"2019-04-06","initial_balance":"300.00"}}}`,
			Settings{
				ContractorDetails: &ContractorDetails{ReportingStartsOn: "2024-05-06", PAYENIPeriod: PAYENIMonthly},
				SubcontractorDetails: &SubcontractorDetails{
					CISDeductionRates: []BandName{BandGross, BandStandard, BandHigher},
					PriorDeductions:   &PriorDeductions{StartDate: "2019-04-06", InitialBalance: "300.00"},
				},
			}},
		{"not registered", `{"contractor_details":null,"subcontractor_details":null}`, Settings{}},
		{"null prior deductions",
			`{"contractor_details":null,"subcontractor_details":{"cis_deduction_rates":["cis_standard"],"prior_deductions":null}}`,
			Settings{SubcontractorDetails: &SubcontractorDetails{CISDeductionRates: []BandName{BandStandard}}}},
		{"absent prior deductions",
			`{"contractor_details":null,"subcontractor_details":{"cis_deduction_rates":["cis_standard"]}}`,
			Settings{SubcontractorDetails: &SubcontractorDetails{CISDeductionRates: []BandName{BandStandard}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := testutil.MockSingleGET(t, "/cis_settings", `{"cis_settings":`+tc.body+`}`)
			got, err := GetSettings(t.Context(), client)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("settings = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestGetSettingsErrors(t *testing.T) {
	testutil.CheckGETErrors(t, GetSettings, "/cis_settings", "cis_settings")
}

func TestUpdateSettings(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts UpdateSettingsOptions
		want string
	}{
		{"register contractor and record prior deductions",
			UpdateSettingsOptions{
				ContractorDetails:    &UpdateContractorDetails{ReportingStartsOn: new("2024-05-06"), PAYENIPeriod: new(PAYENIQuarterly)},
				SubcontractorDetails: &UpdateSubcontractorDetails{PriorDeductions: &PriorDeductions{StartDate: "2019-04-06", InitialBalance: "300.00"}},
			},
			`{"contractor_details":{"reporting_starts_on":"2024-05-06","paye_ni_period":"Quarterly"},"subcontractor_details":{"prior_deductions":{"start_date":"2019-04-06","initial_balance":"300.00"}}}`},
		{"contractor period only",
			UpdateSettingsOptions{ContractorDetails: &UpdateContractorDetails{PAYENIPeriod: new(PAYENIMonthly)}},
			`{"contractor_details":{"paye_ni_period":"Monthly"}}`},
		{"deduction rates only",
			UpdateSettingsOptions{SubcontractorDetails: &UpdateSubcontractorDetails{CISDeductionRates: &[]BandName{BandGross, BandHigher}}},
			`{"subcontractor_details":{"cis_deduction_rates":["cis_gross","cis_higher"]}}`},
		{"clear prior deductions",
			UpdateSettingsOptions{SubcontractorDetails: &UpdateSubcontractorDetails{ClearPriorDeductions: true}},
			`{"subcontractor_details":{"prior_deductions":null}}`},
		{"deregister contractor", UpdateSettingsOptions{DeregisterContractor: true}, `{"contractor_details":null}`},
		{"deregister subcontractor", UpdateSettingsOptions{DeregisterSubcontractor: true}, `{"subcontractor_details":null}`},
		{"deregister both", UpdateSettingsOptions{DeregisterContractor: true, DeregisterSubcontractor: true},
			`{"contractor_details":null,"subcontractor_details":null}`},
		{"update contractor and deregister subcontractor",
			UpdateSettingsOptions{ContractorDetails: &UpdateContractorDetails{ReportingStartsOn: new("2016-04-06")}, DeregisterSubcontractor: true},
			`{"contractor_details":{"reporting_starts_on":"2016-04-06"},"subcontractor_details":null}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := settingsClient(t, `{"cis_settings":`+tc.want+`}`, http.StatusOK,
				`{"cis_settings":{"contractor_details":{"reporting_starts_on":"2024-05-06","paye_ni_period":"Quarterly"},"subcontractor_details":null}}`)
			got, err := UpdateSettings(t.Context(), client, tc.opts)
			if err != nil {
				t.Fatal(err)
			}
			want := Settings{ContractorDetails: &ContractorDetails{ReportingStartsOn: "2024-05-06", PAYENIPeriod: PAYENIQuarterly}}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("settings = %+v, want %+v", got, want)
			}
		})
	}
}

func TestUpdateSettingsRejectsInvalidInput(t *testing.T) {
	if _, err := UpdateSettings(t.Context(), testutil.NoRequests(t), UpdateSettingsOptions{}); err == nil {
		t.Error("accepted an empty update")
	}
}

func TestUpdateSettingsMalformedResponse(t *testing.T) {
	for _, body := range []string{"", "{", "{}", `{"cis_settings":null}`, `{"cis_settings":{"contractor_details":"yes"}}`} {
		client := settingsClient(t, `{"cis_settings":{"contractor_details":null}}`, http.StatusOK, body)
		if _, err := UpdateSettings(t.Context(), client, UpdateSettingsOptions{DeregisterContractor: true}); err == nil {
			t.Errorf("accepted invalid response %q", body)
		}
	}
}

func TestUpdateSettingsPreservesAPIError(t *testing.T) {
	client := settingsClient(t, `{"cis_settings":{"contractor_details":null}}`, http.StatusUnprocessableEntity,
		`{"errors":[{"message":"contractor_details cannot be removed"}]}`)
	_, err := UpdateSettings(t.Context(), client, UpdateSettingsOptions{DeregisterContractor: true})
	var apiErr *freeagent.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusUnprocessableEntity || apiErr.Method != http.MethodPut {
		t.Fatalf("expected HTTP 422 PUT APIError, got %v", err)
	}
}
