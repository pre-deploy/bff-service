package domain

import (
	"context"
)

type Form struct {
	User    User
	Balance Balance
}

type FormService struct {
}

func NewFormService() *FormService {
	return &FormService{}
}

func (f *FormService) MakeForm(ctx context.Context, name string) (Form, error) {
	// Бизнес-валидация
	//....

	return Form{
		User:    User{ID: 1000, Name: name},
		Balance: Balance{Amount: 1000, Currency: "$"}}, nil
}
