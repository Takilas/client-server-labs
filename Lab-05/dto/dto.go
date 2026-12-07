package dto

// CreateIncidentDTO — тіло запиту створення інциденту.
type CreateIncidentDTO struct {
	Title       string `json:"title" binding:"required,min=3,max=100" example:"Overheating on Gateway-01"`
	Description string `json:"description" binding:"required" example:"Core temperature reached 85C"`
	Priority    string `json:"priority" binding:"required,oneof=low medium high critical" example:"critical"`
}

// UpdateStatusDTO — тіло запиту зміни статусу.
type UpdateStatusDTO struct {
	Status string `json:"status" binding:"required,oneof=open in_progress resolved closed" example:"in_progress"`
}

// RegisterDTO — тіло запиту реєстрації.
type RegisterDTO struct {
	Email    string `json:"email" binding:"required,email" example:"engineer@company.internal"`
	Password string `json:"password" binding:"required,min=6" example:"SuperSecretPassword123"`
}

// LoginDTO — тіло запиту входу.
type LoginDTO struct {
	Email    string `json:"email" binding:"required,email" example:"engineer@company.internal"`
	Password string `json:"password" binding:"required" example:"SuperSecretPassword123"`
}

// TokenResponse — відповідь із JWT-токеном.
type TokenResponse struct {
	Token string `json:"token"`
}

// FieldError — помилка валідації окремого поля.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ErrorResponse — уніфікована відповідь з помилкою.
type ErrorResponse struct {
	Error   string       `json:"error"`
	Details []FieldError `json:"details,omitempty"`
}
