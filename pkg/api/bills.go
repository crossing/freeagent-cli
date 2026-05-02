package api

import (
	"bytes"
	"encoding/json"
	"net/http"
)

type Bill struct {
	URL         string     `json:"url,omitempty"`
	Contact     string     `json:"contact"`
	Reference   string     `json:"reference"`
	DatedOn     string     `json:"dated_on"`
	DueOn       string     `json:"due_on"`
	Status      string     `json:"status,omitempty"`
	TotalValue  string     `json:"total_value,omitempty"`
	PaidValue   string     `json:"paid_value,omitempty"`
	DueValue    string     `json:"due_value,omitempty"`
	BillItems   []BillItem `json:"bill_items"`
}

type BillItem struct {
	URL         string `json:"url,omitempty"`
	Category    string `json:"category"`
	TotalValue  string `json:"total_value"`
	Description string `json:"description,omitempty"`
}

type BillsResponse struct {
	Bills []Bill `json:"bills"`
}

type BillRequest struct {
	Bill Bill `json:"bill"`
}

func (c *Client) ListBills() ([]Bill, error) {
	req, err := http.NewRequest(http.MethodGet, c.BaseURL+"/bills", nil)
	if err != nil {
		return nil, err
	}

	var resp BillsResponse
	if err := c.Do(req, &resp); err != nil {
		return nil, err
	}

	return resp.Bills, nil
}

func (c *Client) CreateBill(bill Bill) (*Bill, error) {
	data, err := json.Marshal(BillRequest{Bill: bill})
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest(http.MethodPost, c.BaseURL+"/bills", bytes.NewBuffer(data))
	if err != nil {
		return nil, err
	}

	var resp BillRequest
	if err := c.Do(req, &resp); err != nil {
		return nil, err
	}

	return &resp.Bill, nil
}
