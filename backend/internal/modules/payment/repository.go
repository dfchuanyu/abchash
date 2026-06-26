package payment

import (
	"cloud-platform/backend/internal/shared/db"
)

// ===== PaymentMethod =====

func GetAllPaymentMethods() ([]*PaymentMethod, error) {
	var methods []*PaymentMethod
	err := db.Engine().OrderBy("sort_order ASC, id ASC").Find(&methods)
	return methods, err
}

func GetEnabledPaymentMethods() ([]*PaymentMethod, error) {
	var methods []*PaymentMethod
	err := db.Engine().Where("enabled = ?", true).OrderBy("sort_order ASC, id ASC").Find(&methods)
	return methods, err
}

func GetPaymentMethodByCurrency(currency string) (*PaymentMethod, error) {
	method := &PaymentMethod{}
	has, err := db.Engine().Where("currency = ?", currency).Get(method)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return method, nil
}

func GetPaymentMethodByID(id int64) (*PaymentMethod, error) {
	method := &PaymentMethod{}
	has, err := db.Engine().ID(id).Get(method)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return method, nil
}

func CreatePaymentMethod(method *PaymentMethod) error {
	_, err := db.Engine().Insert(method)
	return err
}

func UpdatePaymentMethod(method *PaymentMethod) error {
	_, err := db.Engine().ID(method.ID).Update(method)
	return err
}

func DeletePaymentMethod(id int64) error {
	_, err := db.Engine().ID(id).Delete(&PaymentMethod{})
	return err
}

