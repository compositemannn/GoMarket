package core_domain

type UserPatch struct {
	Email      *string
	EmailIsSet bool

	Name      *string
	NameIsSet bool

	PhoneNumber      *string
	PhoneNumberIsSet bool
}
