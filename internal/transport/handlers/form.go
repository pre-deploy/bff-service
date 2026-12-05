package httphandlers

import (
	"context"
	"net/http"

	api "github.com/pre-deploy/bff-service/internal/api/upstream"
	"github.com/pre-deploy/bff-service/internal/config"
	"github.com/pre-deploy/bff-service/internal/domain"
)

// FormService описывает интерфейс вашего доменного сервиса из internal/domain/forms.go
type FormService interface {
	MakeForm(ctx context.Context, name string) (domain.Form, error)
}

// Поля UserHandler должны соответствовать полям из api.StrictServerInterface
type FormHandler struct {
	app  *config.App
	form FormService
}

func NewFormHandler(ctx context.Context, form FormService, app *config.App) *FormHandler {
	return &FormHandler{
		form: form,
		app:  app,
	}
}

// RegisterRoutes удовлетворяет интерфейсу RouteRegistrar из router.go
func (f *FormHandler) RegisterRoutes(mux *http.ServeMux) {
	strictHandler := api.NewStrictHandler(f, nil)

	api.HandlerWithOptions(strictHandler, api.StdHTTPServerOptions{
		BaseURL:    "/api/v1",
		BaseRouter: mux,
	})
}

func (f *FormHandler) GetForm(ctx context.Context, request api.GetFormRequestObject) (api.GetFormResponseObject, error) {
	// Получаем из сервиса пользователя с id 1
	user, err := f.app.UserService.GetUser(ctx, 1)
	if err != nil {
		return nil, err
	}

	// Передаем его в доменный сервис
	fm, err := f.form.MakeForm(ctx, user.Name)
	if err != nil {
		return nil, err
	}

	// Формируем типизированный JSON-ответ согласно сгенерированной структуре.
	// Замените fm.Name и fm.Fields на актуальные поля вашей структуры domain.Form
	formName := fm.User.Name     // если это string, берем указатель &formName
	fields := []map[string]any{} // ожидается тип *[]map[string]any

	return api.GetForm200JSONResponse{
		FormName: &formName,
		Fields:   &fields,
	}, nil
}
