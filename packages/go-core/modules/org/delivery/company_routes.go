package delivery

import (
	"errors"

	"github.com/gofiber/fiber/v3"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/usecase/company"
)

func registerCompanyRoutes(api fiber.Router, deps *Deps) error {
	if deps.Guard == nil {
		return errors.New("org delivery: Guard is required")
	}
	svc := company.NewService(company.Deps{
		Tx:             deps.Tx,
		Audit:          deps.Audit,
		Companies:      deps.Companies,
		Locations:      deps.Locations,
		LocationReader: deps.LocationReader,
		Timezone:       deps.Config.App.Timezone,
		TaxReady:       deps.TaxReady,
	})
	h := NewCompanyHandler(svc, deps.Config.App.Timezone)

	authMW := deps.Guard.Auth()
	manageCompany := deps.Guard.RequirePermission("org.company.manage")
	manageTax := deps.Guard.RequirePermission("org.company_tax.manage")

	compGroup := api.Group("/company", authMW)
	compGroup.Get("", manageCompany, h.GetCompany)
	compGroup.Put("", manageCompany, h.UpdateCompany)
	compGroup.Put("/tax", manageTax, h.UpdateTax)

	locGroup := api.Group("/locations", authMW)
	locGroup.Get("", manageCompany, h.ListLocations)
	locGroup.Get("/lookup", h.LookupLocations)
	locGroup.Get("/:id", manageCompany, h.GetLocation)
	locGroup.Put("/:id", manageCompany, h.UpdateLocation)
	return nil
}
