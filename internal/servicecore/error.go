package servicecore

import pkg "dift_backend_go/pricing-service/internal/pkg"

type ServiceError = pkg.BaseError

func NewServiceError(code string, status int, message string) *ServiceError {
	return pkg.NewBaseError(code, status, message)
}
