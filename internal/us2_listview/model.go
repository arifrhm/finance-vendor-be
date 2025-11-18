package us2_listview

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Vendor struct {
	ID              primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	SupplierNumber  string             `json:"supplier_number" bson:"supplier_number"`
	ParentCompany   string             `json:"parent_company" bson:"parent_company"`
	Phone           string             `json:"phone" bson:"phone"`
	Mobile          string             `json:"mobile" bson:"mobile"`
	Email           string             `json:"email" bson:"email"`
	Website         string             `json:"website" bson:"website"`
	Language        string             `json:"language" bson:"language"`
	ExternalCode    string             `json:"external_code" bson:"external_code"`
	TaxNumber       string             `json:"tax_number" bson:"tax_number"`
	IsPKP           bool               `json:"is_pkp" bson:"is_pkp"`
	OneTimeSupplier bool               `json:"one_time_supplier" bson:"one_time_supplier"`
	OnHold          bool               `json:"on_hold" bson:"on_hold"`

	Contacts   []Contact  `json:"contacts" bson:"contacts"`
	Addresses  []Address  `json:"addresses" bson:"addresses"`
	Purchasing Purchasing `json:"purchasing" bson:"purchasing"`
	Accounting Accounting `json:"accounting" bson:"accounting"`

	Status    string    `json:"status" bson:"status"` // Inactive, Active, Suspended
	CreatedAt time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt time.Time `json:"updated_at" bson:"updated_at"`
}

type Contact struct {
	Title       string `json:"title" bson:"title"`
	Name        string `json:"name" bson:"name"`
	Position    string `json:"position" bson:"position"`
	NIK         string `json:"nik" bson:"nik"`
	Mobile      string `json:"mobile" bson:"mobile"`
	Email       string `json:"email" bson:"email"`
	DisplayName string `json:"display_name" bson:"display_name"`
	Purpose     string `json:"purpose" bson:"purpose"`
}

type Address struct {
	Primary     bool   `json:"primary" bson:"primary"`
	AddressType string `json:"address_type" bson:"address_type"`
	Street      string `json:"street" bson:"street"`
	Country     string `json:"country" bson:"country"`
	Province    string `json:"province" bson:"province"`
	City        string `json:"city" bson:"city"`
	District    string `json:"district" bson:"district"`
	PostalCode  string `json:"postal_code" bson:"postal_code"`
	Latitude    string `json:"latitude" bson:"latitude"`
	Longitude   string `json:"longitude" bson:"longitude"`
}

type Purchasing struct {
	PaymentTerms   string   `json:"payment_terms" bson:"payment_terms"`
	PaymentMethod  string   `json:"payment_method" bson:"payment_method"`
	POMethod       string   `json:"po_method" bson:"po_method"`
	POChangeMethod string   `json:"po_change_method" bson:"po_change_method"`
	POEmail        string   `json:"po_email" bson:"po_email"`
	BuyerReview    bool     `json:"buyer_review" bson:"buyer_review"`
	PurchasingOrgs []string `json:"purchasing_orgs" bson:"purchasing_orgs"`
	Commodities    []string `json:"commodities" bson:"commodities"`
	ShippingTerms  string   `json:"shipping_terms" bson:"shipping_terms"`
	Currency       string   `json:"currency" bson:"currency"`
}

type Accounting struct {
	ARNumber      string `json:"ar_number" bson:"ar_number"`
	APNumber      string `json:"ap_number" bson:"ap_number"`
	WHT           string `json:"wht" bson:"wht"`
	VAT           string `json:"vat" bson:"vat"`
	Bank          string `json:"bank" bson:"bank"`
	AccountNumber string `json:"account_number" bson:"account_number"`
}

type ListViewRequest struct {
	Page      int                    `json:"page"`
	Limit     int                    `json:"limit"`
	SortBy    string                 `json:"sort_by"`
	SortOrder string                 `json:"sort_order"` // asc, desc
	Filters   map[string]interface{} `json:"filters"`
}

type ListViewResponse struct {
	Data       []Vendor `json:"data"`
	Total      int64    `json:"total"`
	Page       int      `json:"page"`
	Limit      int      `json:"limit"`
	TotalPages int      `json:"total_pages"`
}
