package storage

func ListWebhookConfigs() ([]WebhookConfig, error) {
	var list []WebhookConfig
	err := DB.Order("id ASC").Find(&list).Error
	return list, err
}

func ListEnabledWebhookConfigs() ([]WebhookConfig, error) {
	var list []WebhookConfig
	err := DB.Where("enabled = ?", true).Find(&list).Error
	return list, err
}

func GetWebhookConfigByID(id uint) (*WebhookConfig, error) {
	var w WebhookConfig
	if err := DB.First(&w, id).Error; err != nil {
		return nil, err
	}
	return &w, nil
}

func CreateWebhookConfig(w *WebhookConfig) error {
	return DB.Create(w).Error
}

func UpdateWebhookConfig(w *WebhookConfig) error {
	return DB.Save(w).Error
}

func DeleteWebhookConfig(id uint) error {
	return DB.Delete(&WebhookConfig{}, id).Error
}
