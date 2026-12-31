package delivery

import (
	"time"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/usecase/company"
)

// TaxStatusResponse mirrors api-spec/modules/org/company.yaml#/components/schemas/TaxStatus.
type TaxStatusResponse struct {
	IsPKP    bool    `json:"is_pkp"`
	PKPSince *string `json:"pkp_since"`
	Locked   bool    `json:"locked"`
}

// CompanyResponse mirrors api-spec/modules/org/company.yaml#/components/schemas/Company.
type CompanyResponse struct {
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	LegalName  *string           `json:"legal_name"`
	Address    *string           `json:"address"`
	City       *string           `json:"city"`
	PostalCode *string           `json:"postal_code"`
	Phone      *string           `json:"phone"`
	Email      *string           `json:"email"`
	NPWP       *string           `json:"npwp"`
	Tax        TaxStatusResponse `json:"tax"`
	Timezone   string            `json:"timezone"`
	Currency   string            `json:"currency"`
	Version    int               `json:"version"`
}

// UpdateCompanyRequest mirrors api-spec/modules/org/company.yaml#/components/schemas/UpdateCompanyRequest.
type UpdateCompanyRequest struct {
	Name       string  `json:"name" validate:"required,min=1,max=150"`
	LegalName  *string `json:"legal_name" validate:"omitempty,max=200"`
	Address    *string `json:"address"`
	City       *string `json:"city" validate:"omitempty,max=100"`
	PostalCode *string `json:"postal_code" validate:"omitempty,max=10"`
	Phone      *string `json:"phone" validate:"omitempty,max=30"`
	Email      *string `json:"email" validate:"omitempty,email,max=254"`
	NPWP       *string `json:"npwp"`
	Version    int     `json:"version" validate:"required,min=1"`
}

// UpdateTaxRequest mirrors api-spec/modules/org/company.yaml#/components/schemas/UpdateTaxRequest.
type UpdateTaxRequest struct {
	IsPKP    *bool   `json:"is_pkp" validate:"required"`
	PKPSince *string `json:"pkp_since"`
	NPWP     *string `json:"npwp"`
	Version  int     `json:"version" validate:"required,min=1"`
}

// LocationResponse mirrors api-spec/modules/org/company.yaml#/components/schemas/Location.
type LocationResponse struct {
	ID         string  `json:"id"`
	Type       string  `json:"type"`
	Code       string  `json:"code"`
	Name       string  `json:"name"`
	Address    *string `json:"address"`
	City       *string `json:"city"`
	PostalCode *string `json:"postal_code"`
	Phone      *string `json:"phone"`
	Status     string  `json:"status"`
	Version    int     `json:"version"`
}

// LocationLookupItemResponse mirrors api-spec/modules/org/company.yaml#/components/schemas/LocationLookupItem.
type LocationLookupItemResponse struct {
	ID   string `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
	Type string `json:"type"`
}

// UpdateLocationRequest mirrors api-spec/modules/org/company.yaml#/components/schemas/UpdateLocationRequest.
type UpdateLocationRequest struct {
	Code       string  `json:"code" validate:"required,min=2,max=10"`
	Name       string  `json:"name" validate:"required,min=1,max=150"`
	Address    *string `json:"address"`
	City       *string `json:"city" validate:"omitempty,max=100"`
	PostalCode *string `json:"postal_code" validate:"omitempty,max=10"`
	Phone      *string `json:"phone" validate:"omitempty,max=30"`
	Version    int     `json:"version" validate:"required,min=1"`
}

func companyResponseFromView(v company.CompanyView, tz *time.Location) CompanyResponse {
	if tz == nil {
		tz = time.UTC
	}
	var pkpSince *string
	if v.Tax.PKPSince != nil {
		formatted := v.Tax.PKPSince.In(tz).Format(time.DateOnly)
		pkpSince = &formatted
	}
	return CompanyResponse{
		ID:         v.Company.ID,
		Name:       v.Company.Name,
		LegalName:  v.Company.LegalName,
		Address:    v.Company.Address,
		City:       v.Company.City,
		PostalCode: v.Company.PostalCode,
		Phone:      v.Company.Phone,
		Email:      v.Company.Email,
		NPWP:       v.Company.NPWP,
		Tax: TaxStatusResponse{
			IsPKP:    v.Tax.IsPKP,
			PKPSince: pkpSince,
			Locked:   v.Tax.Locked,
		},
		Timezone: v.Timezone,
		Currency: v.Currency,
		Version:  v.Company.Version,
	}
}

func locationResponseFromDomain(l domain.Location) LocationResponse {
	return LocationResponse{
		ID:         l.ID,
		Type:       l.Type,
		Code:       l.Code,
		Name:       l.Name,
		Address:    l.Address,
		City:       l.City,
		PostalCode: l.PostalCode,
		Phone:      l.Phone,
		Status:     l.Status,
		Version:    l.Version,
	}
}

func locationLookupFromSummary(s domain.LocationSummary) LocationLookupItemResponse {
	return LocationLookupItemResponse{
		ID:   s.ID,
		Code: s.Code,
		Name: s.Name,
		Type: s.Type,
	}
}
