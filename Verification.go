package idenfy

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

func (v Verification) GetData(ctx context.Context, c *Client) (*VerificationData, error) {
	return c.GetVerificationData(ctx, v.ScanRef)
}

// GetVerifications Returns a list of verifications
func (c *Client) ListVerifications(ctx context.Context, opts ...VerificationListOption) ([]Verification, error) {
	params := &url.Values{}
	for _, opt := range opts {
		if err := opt(params); err != nil {
			return nil, err
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.apiEndpoint("/kyc/identifications/?"+params.Encode()), nil)
	if err != nil {
		return nil, err
	}
	c.setRequestParameters(req)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 201 && resp.StatusCode != 200 {
		return nil, ErrServerError
	}
	var reply VerificationListReply
	err = json.NewDecoder(resp.Body).Decode(&reply)
	if err != nil {
		return nil, err
	}
	return reply.Results, nil
}

// GetVerificationData Returns data for a verification based on scanRef
func (c *Client) GetVerificationData(ctx context.Context, scanRef string) (*VerificationData, error) {
	reqJson := map[string]string{
		"scanRef": scanRef,
	}
	reqJsonBytes, err := json.Marshal(reqJson)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.apiEndpoint("/api/v2/data"), bytes.NewBuffer(reqJsonBytes))
	if err != nil {
		return nil, err
	}
	c.setRequestParameters(req)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 201 && resp.StatusCode != 200 {
		return nil, ErrServerError
	}
	var data VerificationData
	err = json.NewDecoder(resp.Body).Decode(&data)
	if err != nil {
		return nil, err
	}
	return &data, nil
}

type VerificationListOption func(params *url.Values) error

func WithListVerificationClientId(clientId string) VerificationListOption {
	return func(params *url.Values) error {
		params.Add("clientId", clientId)
		return nil
	}
}

func WithListVerificationPage(page int) VerificationListOption {
	return func(params *url.Values) error {
		params.Add("page", fmt.Sprintf("%d", page))
		return nil
	}
}

func WithListVerificationPerPage(perPage int) VerificationListOption {
	return func(params *url.Values) error {
		params.Add("perPage", fmt.Sprintf("%d", perPage))
		return nil
	}
}

type VerificationListReply struct {
	Count    int64          `json:"count"`
	Next     string         `json:"next"`
	Previous string         `json:"previous"`
	Results  []Verification `json:"results"`
}

type Verification struct {
	ScanRef   string `json:"scanRef"`
	Status    string `json:"status"`
	Suspected bool   `json:"suspected"`
}

type VerificationData struct {
	DocFirstName           string   `json:"docFirstName"`
	DocLastName            string   `json:"docLastName"`
	DocNumber              string   `json:"docNumber"`
	DocPersonalCode        string   `json:"docPersonalCode"`
	DocExpiry              string   `json:"docExpiry"`
	DocDob                 string   `json:"docDob"`
	DocDateOfIssue         string   `json:"docDateOfIssue"`
	DocType                string   `json:"docType"`
	DocSex                 string   `json:"docSex"`
	DocNationality         string   `json:"docNationality"`
	DocIssuingCountry      string   `json:"docIssuingCountry"`
	BirthPlace             string   `json:"birthPlace"`
	Authority              string   `json:"authority"`
	Address                string   `json:"address"`
	DocTemporaryAddress    string   `json:"docTemporaryAddress"`
	MothersMaidenName      string   `json:"mothersMaidenName"`
	DocPatronymic          string   `json:"docPatronymic"`
	DocBirthName           string   `json:"docBirthName"`
	DriverLicenseCategory  string   `json:"driverLicenseCategory"`
	ManuallyDataChanged    bool     `json:"manuallyDataChanged"`
	FullName               string   `json:"fullName"`
	OrgFirstName           string   `json:"orgFirstName"`
	OrgLastName            string   `json:"orgLastName"`
	OrgNationality         string   `json:"orgNationality"`
	OrgBirthPlace          string   `json:"orgBirthPlace"`
	OrgAuthority           string   `json:"orgAuthority"`
	OrgAddress             string   `json:"orgAddress"`
	OrgMothersMaidenName   string   `json:"orgMothersMaidenName"`
	OrgPatronymic          string   `json:"orgPatronymic"`
	OrgBirthName           string   `json:"orgBirthName"`
	SelectedCountry        string   `json:"selectedCountry"`
	AgeEstimate            string   `json:"ageEstimate"`
	ClientIpProxyRiskLevel string   `json:"clientIpProxyRiskLevel"`
	DuplicateFaces         []string `json:"duplicateFaces"`
	DuplicateDocFaces      []string `json:"duplicateDocFaces"`
	// Could be anything, just return the raw message.
	AdditionalData json.RawMessage `json:"additionalData"`
	// There, but no details in the doc yet, just give the raw message.
	QuestionnaireAnswers json.RawMessage `json:"questionnaireAnswers"`
	ScanRef              string          `json:"scanRef"`
	ClientId             string          `json:"clientId"`
}
