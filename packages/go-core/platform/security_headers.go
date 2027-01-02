package platform

import "github.com/gofiber/fiber/v3"

const (
	headerXContentTypeOptions       = "X-Content-Type-Options"
	headerXFrameOptions             = "X-Frame-Options"
	headerContentSecurityPolicy     = "Content-Security-Policy"
	headerReferrerPolicy            = "Referrer-Policy"
	headerCrossOriginResourcePolicy = "Cross-Origin-Resource-Policy"

	valueNoSniff             = "nosniff"
	valueDeny                = "DENY"
	valueCSPNone             = "default-src 'none'; frame-ancestors 'none'"
	valueNoReferrer          = "no-referrer"
	valueCrossOriginSameSite = "same-site"
)

var securityHeaders = [5][2]string{
	{headerXContentTypeOptions, valueNoSniff},
	{headerXFrameOptions, valueDeny},
	{headerContentSecurityPolicy, valueCSPNone},
	{headerReferrerPolicy, valueNoReferrer},
	{headerCrossOriginResourcePolicy, valueCrossOriginSameSite},
}

func securityHeadersMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		for _, h := range securityHeaders {
			c.Set(h[0], h[1])
		}
		return c.Next()
	}
}
