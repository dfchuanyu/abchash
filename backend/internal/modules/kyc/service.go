package kyc

import (
	"errors"
	"strings"
	"time"

	"cloud-platform/backend/internal/modules/user"
	"cloud-platform/backend/internal/shared/db"
)

// GetMyKYC returns latest KYC for user
func GetMyKYC(userID int64) (*KYCRequest, error) {
	return GetLatestKYCByUserID(userID)
}

// SubmitKYC creates or updates a KYC request
func SubmitKYC(userID int64, req SubmitKYCReq) (*KYCRequest, error) {
	latest, err := GetLatestKYCByUserID(userID)
	if err != nil {
		return nil, err
	}
	if latest != nil {
		if latest.Status == string(KYCStatusPending) {
			return nil, errors.New("当前正在审核中，请勿重复提交")
		}
		if latest.Status == string(KYCStatusApproved) {
			return nil, errors.New("已通过审核，无需重复提交")
		}
	}

	if latest != nil && latest.Status == string(KYCStatusRejected) {
		latest.FullName = strings.TrimSpace(req.FullName)
		latest.Country = strings.TrimSpace(req.Country)
		latest.IDType = strings.TrimSpace(req.IDType)
		latest.IDNumber = strings.TrimSpace(req.IDNumber)
		latest.IDFrontURL = strings.TrimSpace(req.IDFrontURL)
		latest.IDBackURL = strings.TrimSpace(req.IDBackURL)
		latest.SelfieURL = strings.TrimSpace(req.SelfieURL)
		latest.Address = strings.TrimSpace(req.Address)
		latest.Status = string(KYCStatusPending)
		latest.AdminID = nil
		latest.AdminRemark = ""
		latest.ReviewedAt = nil
		if err := UpdateKYCRequest(latest); err != nil {
			return nil, err
		}
		return latest, nil
	}

	newReq := &KYCRequest{
		UserID:     userID,
		Level:      1,
		FullName:   strings.TrimSpace(req.FullName),
		Country:    strings.TrimSpace(req.Country),
		IDType:     strings.TrimSpace(req.IDType),
		IDNumber:   strings.TrimSpace(req.IDNumber),
		IDFrontURL: strings.TrimSpace(req.IDFrontURL),
		IDBackURL:  strings.TrimSpace(req.IDBackURL),
		SelfieURL:  strings.TrimSpace(req.SelfieURL),
		Address:    strings.TrimSpace(req.Address),
		Status:     string(KYCStatusPending),
	}
	if err := CreateKYCRequest(newReq); err != nil {
		return nil, err
	}
	return newReq, nil
}

// AdminReviewKYC handles admin review
func AdminReviewKYC(id int64, status string, adminID int64, remark string) error {
	req, err := GetKYCByID(id)
	if err != nil {
		return err
	}
	if req == nil {
		return errors.New("kyc request not found")
	}
	if req.Status != string(KYCStatusPending) {
		return errors.New("kyc request already processed")
	}
	if status != string(KYCStatusApproved) && status != string(KYCStatusRejected) {
		return errors.New("invalid status, must be approved or rejected")
	}

	now := time.Now()
	req.Status = status
	req.AdminID = &adminID
	req.AdminRemark = remark
	req.ReviewedAt = &now
	return UpdateKYCRequest(req)
}

// AdminListKYC lists KYC requests with user info
func AdminListKYC(query AdminListKYCQuery) ([]*AdminKYCItem, int64, error) {
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 20
	}

	var userIDs []int64
	if query.Search != "" {
		ids, err := findUserIDsBySearch(query.Search)
		if err != nil {
			return nil, 0, err
		}
		if len(ids) == 0 {
			return []*AdminKYCItem{}, 0, nil
		}
		userIDs = ids
	}
	if query.UserID > 0 {
		userIDs = []int64{query.UserID}
	}

	list, total, err := AdminListKYCRequests(query.Status, userIDs, query.Page, query.PageSize)
	if err != nil {
		return nil, 0, err
	}
	if len(list) == 0 {
		return []*AdminKYCItem{}, total, nil
	}

	userMap, err := getUserMap(list)
	if err != nil {
		return nil, 0, err
	}

	items := make([]*AdminKYCItem, 0, len(list))
	for _, item := range list {
		u := userMap[item.UserID]
		items = append(items, &AdminKYCItem{
			KYCRequest: item,
			UserEmail:  getUserEmail(u),
			Username:   getUsername(u),
		})
	}
	return items, total, nil
}

func findUserIDsBySearch(keyword string) ([]int64, error) {
	keyword = strings.TrimSpace(keyword)
	if keyword == "" {
		return nil, nil
	}
	var ids []int64
	err := db.Engine().
		Table("users").
		Where("username LIKE ? OR email LIKE ?", "%"+keyword+"%", "%"+keyword+"%").
		Cols("id").
		Find(&ids)
	return ids, err
}

func getUserMap(list []*KYCRequest) (map[int64]*user.User, error) {
	ids := make([]int64, 0, len(list))
	seen := make(map[int64]struct{})
	for _, item := range list {
		if _, ok := seen[item.UserID]; ok {
			continue
		}
		seen[item.UserID] = struct{}{}
		ids = append(ids, item.UserID)
	}

	var users []user.User
	if err := db.Engine().In("id", ids).Find(&users); err != nil {
		return nil, err
	}
	userMap := make(map[int64]*user.User, len(users))
	for i := range users {
		userMap[users[i].ID] = &users[i]
	}
	return userMap, nil
}

func getUserEmail(u *user.User) string {
	if u == nil {
		return ""
	}
	return u.Email
}

func getUsername(u *user.User) string {
	if u == nil {
		return ""
	}
	return u.Username
}
