package hts

import (
	"context"
	"errors"
	"regexp"
	"strings"
)

const (
	StatusValid          = "VALID"
	StatusWarning        = "WARNING"
	StatusInvalidSyntax  = "INVALID_SYNTAX"
	StatusNotFound       = "NOT_FOUND"
	StatusNotDeclarable  = "NOT_DECLARABLE"
	SeverityError        = "ERROR"
	SeverityWarning      = "WARNING"
)

type ValidateRequest struct {
	HTSCode       string `json:"htsCode"`
	EntryDate     string `json:"entryDate,omitempty"`
	UnitOfMeasure string `json:"unitOfMeasure,omitempty"`
	ShipmentID    string `json:"shipmentId,omitempty"`
	LineID        string `json:"lineId,omitempty"`
}

type Checks struct {
	SyntaxValid bool `json:"syntaxValid"`
	Exists      bool `json:"exists"`
	Declarable  bool `json:"declarable"`
	UnitKnown   bool `json:"unitKnown"`
}

type Message struct {
	Code     string `json:"code"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
}

type ValidateResponse struct {
	InputCode      string     `json:"inputCode"`
	NormalizedCode string     `json:"normalizedCode"`
	Status         string     `json:"status"`
	Checks         Checks     `json:"checks"`
	Commodity      *Commodity `json:"commodity"`
	Messages       []Message  `json:"messages"`
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

var digitsRE = regexp.MustCompile(`[^0-9]`)

func normalize(code string) string {
	return digitsRE.ReplaceAllString(code, "")
}

func (s *Service) Validate(ctx context.Context, req ValidateRequest) (*ValidateResponse, error) {
	resp := &ValidateResponse{
		InputCode: req.HTSCode,
		Messages:  []Message{},
	}

	normalized := normalize(req.HTSCode)
	resp.NormalizedCode = normalized

	if len(normalized) != 10 {
		resp.Status = StatusInvalidSyntax
		resp.Checks = Checks{}
		resp.Messages = append(resp.Messages, Message{
			Code:     "INVALID_SYNTAX",
			Severity: SeverityError,
			Message:  "U.S. import HTS code must normalize to exactly 10 digits.",
		})
		return resp, nil
	}
	resp.Checks.SyntaxValid = true

	commodity, err := s.repo.FindByDigits(ctx, normalized)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			resp.Status = StatusNotFound
			resp.Messages = append(resp.Messages, Message{
				Code:     "NOT_FOUND",
				Severity: SeverityError,
				Message:  "HTS code not found in imported USITC dataset.",
			})
			return resp, nil
		}
		return nil, err
	}
	resp.Checks.Exists = true
	resp.Commodity = commodity

	if !commodity.IsDeclarable {
		resp.Status = StatusNotDeclarable
		resp.Messages = append(resp.Messages, Message{
			Code:     "NOT_DECLARABLE",
			Severity: SeverityError,
			Message:  "HTS code exists but is not declarable at the 10-digit level.",
		})
		return resp, nil
	}
	resp.Checks.Declarable = true

	unitKnown := true
	if req.UnitOfMeasure != "" {
		if commodity.UnitOfQuantity == "" || !strings.Contains(
			strings.ToLower(commodity.UnitOfQuantity),
			strings.ToLower(req.UnitOfMeasure),
		) {
			unitKnown = false
			resp.Messages = append(resp.Messages, Message{
				Code:     "UNIT_MISMATCH",
				Severity: SeverityWarning,
				Message:  "Provided unit of measure does not match the HTS code's unit of quantity.",
			})
		}
	}
	resp.Checks.UnitKnown = unitKnown

	resp.Status = StatusValid
	if strings.TrimSpace(commodity.AdditionalDuties) != "" {
		resp.Status = StatusWarning
		resp.Messages = append(resp.Messages, Message{
			Code:     "ADDITIONAL_DUTIES",
			Severity: SeverityWarning,
			Message:  "HTS code has additional duties that may apply.",
		})
	}

	return resp, nil
}

func (s *Service) Lookup(ctx context.Context, code string) (*Commodity, string, error) {
	normalized := normalize(code)
	if len(normalized) != 10 {
		return nil, normalized, ErrInvalidSyntax
	}
	c, err := s.repo.FindByDigits(ctx, normalized)
	return c, normalized, err
}

var ErrInvalidSyntax = errors.New("invalid syntax: HTS code must normalize to 10 digits")
