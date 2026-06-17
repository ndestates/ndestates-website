package dto

// ContactInternalEmailProps contains the props for the internal contact notification email.
// This email is sent to ND Estates staff when someone submits the contact form.
type ContactInternalEmailProps struct {
	NameTitle   string `prop:"name_title"`

	FirstName   string `prop:"first_name"`

	LastName    string `prop:"last_name"`

	Email       string `prop:"email"`

	Phone       string `prop:"phone"`

	Message     string `prop:"message"`

	ConsentData string `prop:"consent_data"`

	SubmittedAt string `prop:"submitted_at"`
}

// ValuationInternalEmailProps contains the props for the internal valuation notification email.
// This email is sent to ND Estates staff when someone requests a property valuation.
type ValuationInternalEmailProps struct {
	ValuationType     string `prop:"valuation_type"`

	PreferredDatetime string `prop:"preferred_datetime"`

	NameTitle         string `prop:"name_title"`

	FirstName         string `prop:"first_name"`

	LastName          string `prop:"last_name"`

	Email             string `prop:"email"`

	Phone             string `prop:"phone"`

	Address           string `prop:"address"`

	Bedrooms          string `prop:"bedrooms"`

	Bathrooms         string `prop:"bathrooms"`

	Notes             string `prop:"notes"`

	ConsentData       string `prop:"consent_data"`

	SubmittedAt       string `prop:"submitted_at"`

	SourcePage        string `prop:"source_page"`
}

// BookViewingInternalEmailProps contains the props for the internal book viewing notification email.
// This email is sent to ND Estates staff when someone requests a property viewing.
type BookViewingInternalEmailProps struct {
	PropertyRef       string `prop:"property_ref"`

	PropertyTitle     string `prop:"property_title"`

	PropertyPrice     string `prop:"property_price"`

	PreferredDatetime string `prop:"preferred_datetime"`

	NameTitle         string `prop:"name_title"`

	FirstName         string `prop:"first_name"`

	LastName          string `prop:"last_name"`

	Email             string `prop:"email"`

	Phone             string `prop:"phone"`

	Message           string `prop:"message"`

	ConsentData       string `prop:"consent_data"`

	SubmittedAt       string `prop:"submitted_at"`
}
