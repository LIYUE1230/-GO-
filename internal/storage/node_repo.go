package storage

import "gorm.io/gorm"

func ListNodes() ([]Node, error) {
	var list []Node
	err := DB.Where("deleted_at IS NULL").Order("id ASC").Find(&list).Error
	return list, err
}

func GetNodeByID(id uint) (*Node, error) {
	var n Node
	err := DB.First(&n, id).Error
	if err != nil {
		return nil, err
	}
	return &n, nil
}

func CreateNode(n *Node) error {
	return DB.Create(n).Error
}

func DeleteNode(id uint) error {
	return DB.Delete(&Node{}, id).Error
}

func UpdateNodeStatus(id uint, status string) error {
	return DB.Model(&Node{}).Where("id = ?", id).Update("status", status).Error
}

func UpdateNode(n *Node) error {
	return DB.Save(n).Error
}

func CountNodes() (int64, error) {
	var c int64
	err := DB.Model(&Node{}).Count(&c).Error
	return c, err
}

func CountOnlineNodes() (int64, error) {
	var c int64
	err := DB.Model(&Node{}).Where("status = ?", NodeStatusOnline).Count(&c).Error
	return c, err
}

func NodesForCollect() ([]Node, error) {
	var list []Node
	err := DB.Where("deleted_at IS NULL").Find(&list).Error
	return list, err
}

// WithTx 在事务中执行
func WithTx(fn func(tx *gorm.DB) error) error {
	return DB.Transaction(fn)
}
