package kyc

import (
	"cloud-platform/backend/internal/shared/db"
)

// CreateKYCRequest creates a new KYC request
func CreateKYCRequest(req *KYCRequest) error {
	_, err := db.Engine().Insert(req)
	return err
}

// UpdateKYCRequest updates a KYC request
func UpdateKYCRequest(req *KYCRequest) error {
	_, err := db.Engine().ID(req.ID).AllCols().Update(req)
	return err
}

// GetKYCByID gets a KYC request by ID
func GetKYCByID(id int64) (*KYCRequest, error) {
	req := &KYCRequest{}
	has, err := db.Engine().ID(id).Get(req)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return req, nil
}

// GetLatestKYCByUserID gets latest KYC request by user ID
func GetLatestKYCByUserID(userID int64) (*KYCRequest, error) {
	req := &KYCRequest{}
	has, err := db.Engine().
		Where("user_id = ?", userID).
		Desc("created_at").
		Get(req)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return req, nil
}

// AdminListKYCRequests lists KYC requests for admin with filters
func AdminListKYCRequests(status string, userIDs []int64, page, pageSize int) ([]*KYCRequest, int64, error) {
	var list []*KYCRequest
	session := db.Engine().NewSession()
	defer session.Close()

	if status != "" {
		session = session.Where("status = ?", status)
	}
	if len(userIDs) > 0 {
		session = session.In("user_id", userIDs)
	}

	total, err := session.
		Desc("created_at").
		Limit(pageSize, (page-1)*pageSize).
		FindAndCount(&list)
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
}
