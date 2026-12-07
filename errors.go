package pharmacymanager

import (
	"webtyp.com/model"
)

const (
	// 404
	ErrNotFound         model.NotFound = "Nothing was found with that id"
	ErrProductNotFound  model.NotFound = "The catalog has no such product"
	ErrLocationNotFound model.NotFound = "There is no such storage location"
	ErrBatchNotFound    model.NotFound = "The batch does not exist"

	// 409
	ErrSkuExists           model.Conflict = "Another product already uses this SKU"
	ErrLocationNameExists  model.Conflict = "That location name is taken"
	ErrBatchExists         model.Conflict = "A batch with that number already exists for the product"
	ErrConflict            model.Conflict = "Someone else changed this record; reload it and try again"
	ErrBatchExpiryMismatch model.Conflict = "The expiration differs from the one already registered for the batch"
	ErrBatchCostMismatch   model.Conflict = "That batch number was received earlier at another cost"

	// 400
	ErrInsufficientStock    model.Invalid = "Not enough stock"
	ErrBatchExpired         model.Invalid = "This batch has expired"
	ErrExpiryRequired       model.Invalid = "Each batch needs the day it expires"
	ErrSaleNeedsPrice       model.Invalid = "To sell a product, give it a price above zero"
	ErrNotForSale           model.Invalid = "The product is not offered for sale"
	ErrTaxTreatmentRequired model.Invalid = "Choose whether the product is TAXED or EXEMPT"
	ErrUnit                 model.Invalid = "Unknown unit of measure"
	ErrMovementType         model.Invalid = "This movement type is not allowed here"
	ErrBatchNumber          model.Invalid = "Give the batch its number"
	ErrUnitCost             model.Invalid = "A cost below zero is not allowed"
	ErrProductInUse         model.Invalid = "Products with batches cannot be deleted"
	ErrLocationInUse        model.Invalid = "Empty the location's stock before deleting it"
	ErrSameLocation         model.Invalid = "Origin and destination must differ"
	ErrProductInactive      model.Invalid = "This product was deactivated"
	ErrLocationInactive     model.Invalid = "Reactivate the location before using it"
	ErrNoRecords            model.Invalid = "No records to save"
	ErrNoIds                model.Invalid = "No ids were given"
	ErrUnknownField         model.Invalid = "The update names a field this module does not have"
	ErrDays                 model.Invalid = "Days must be zero or more"
	ErrCannotRead           model.Invalid = "The request could not be read"
	ErrOperationKind        model.Invalid = "Unknown operation"
	ErrFieldNotEditable     model.Invalid = "That field is read-only"
	ErrTenantRequired       model.Invalid = "The tenant is missing"
)
