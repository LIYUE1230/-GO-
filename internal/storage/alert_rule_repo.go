package storage

func ListAlertRules() ([]AlertRule, error) {
	var list []AlertRule
	err := DB.Order("id ASC").Find(&list).Error
	return list, err
}

func ListEnabledAlertRules() ([]AlertRule, error) {
	var list []AlertRule
	err := DB.Where("enabled = ?", true).Order("id ASC").Find(&list).Error
	return list, err
}

func GetAlertRuleByID(id uint) (*AlertRule, error) {
	var r AlertRule
	if err := DB.First(&r, id).Error; err != nil {
		return nil, err
	}
	return &r, nil
}

func CreateAlertRule(r *AlertRule) error {
	return DB.Create(r).Error
}

func UpdateAlertRule(r *AlertRule) error {
	return DB.Save(r).Error
}

func DeleteAlertRule(id uint) error {
	return DB.Delete(&AlertRule{}, id).Error
}
