package users_service

import (
	"fmt"

	core_errors "github.com/compositemannn/GoMarket/internal/core/errors"
	"github.com/go-playground/validator/v10"
)

var inputValidator = validator.New()

type CreateUserInput struct {
	Role        string  `validate:"required,oneof=buyer seller"`
	Email       string  `validate:"required,email"`
	Password    string  `validate:"required,min=8"`
	PhoneNumber *string `validate:"omitempty,e164"`
	Name        string  `validate:"required,min=3,max=100"`
}

type LoginUserInput struct {
	Login    string `validate:"required"`
	Password string `validate:"required"`
}

type ChangePasswordInput struct {
	OldPassword string `validate:"required"`
	NewPassword string `validate:"required,min=8"`
}

type PatchUserInput struct {
	Password string `validate:"required"`

	Email      *string
	EmailIsSet bool

	PhoneNumber      *string
	PhoneNumberIsSet bool

	Name      *string
	NameIsSet bool
}

type DeleteUserInput struct {
	Password string `validate:"required"`
}

func (i *CreateUserInput) Validate() error {
	if err := inputValidator.Struct(i); err != nil {
		return fmt.Errorf(
			"%w: validate create user input: %v",
			core_errors.ErrInvalidArgument,
			err,
		)
	}
	return nil
}

func (i *LoginUserInput) Validate() error {
	if err := inputValidator.Struct(i); err != nil {
		return fmt.Errorf(
			"%w: validate login user input: %v",
			core_errors.ErrInvalidArgument,
			err,
		)
	}
	return nil
}

func (i *ChangePasswordInput) Validate() error {
	if err := inputValidator.Struct(i); err != nil {
		return fmt.Errorf(
			"%w: validate change password input: %v",
			core_errors.ErrInvalidArgument,
			err,
		)
	}
	return nil
}

func (i *PatchUserInput) Validate() error { // валидируем, отталкиваясь от Nullable
	if err := inputValidator.Struct(i); err != nil {
		return fmt.Errorf(
			"%w: validate patch user input: %v",
			core_errors.ErrInvalidArgument,
			err,
		)
	}

	if !i.EmailIsSet && !i.NameIsSet && !i.PhoneNumberIsSet {
		return fmt.Errorf(
			"%w: no fields to update",
			core_errors.ErrInvalidArgument,
		)
	}

	if i.EmailIsSet {
		if i.Email == nil {
			return fmt.Errorf(
				"%w: email cannot be null",
				core_errors.ErrInvalidArgument,
			)
		}

		if err := inputValidator.Var(*i.Email, "required,email"); err != nil {
			return fmt.Errorf(
				"%w: invalid email: %v",
				core_errors.ErrInvalidArgument,
				err,
			)
		}
	}

	if i.NameIsSet {
		if i.Name == nil {
			return fmt.Errorf(
				"%w: name cannot be null",
				core_errors.ErrInvalidArgument,
			)
		}

		if err := inputValidator.Var(*i.Name, "required,min=3,max=100"); err != nil {
			return fmt.Errorf(
				"%w: invalid name: %v",
				core_errors.ErrInvalidArgument,
				err,
			)
		}
	}

	if i.PhoneNumberIsSet && i.PhoneNumber != nil {
		if err := inputValidator.Var(*i.PhoneNumber, "required,e164"); err != nil {
			return fmt.Errorf(
				"%w: invalid phone number: %v",
				core_errors.ErrInvalidArgument,
				err,
			)
		}
	}

	return nil
}

func (i *DeleteUserInput) Validate() error {
	if err := inputValidator.Struct(i); err != nil {
		return fmt.Errorf(
			"%w: validate delete user input: %v",
			core_errors.ErrInvalidArgument,
			err,
		)
	}
	return nil
}
