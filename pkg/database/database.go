package database

import "gorm.io/gorm"

var db *gorm.DB

// 检查ip是否被ban
func CheckIP(ip string) bool {
	// 查询数据库
	var banIP BanIP
	db.First(&banIP, "remote_ip = ?", ip)
	return banIP.ID == 0 // 如果ID为0，则说明ip未被ban
}

// 添加auth记录
func AddAuthRecord(authRecord *AuthRecord) {
	// 添加认证记录
	db.Create(authRecord)

	// 如果认证失败, 则判断是否需要ban ip
	if authRecord.Status == 1 {
		// 如果最近连续3次失败则ban ip
		var recentRecords []AuthRecord
		db.Model(&AuthRecord{}).
			Where("remote_ip = ?", authRecord.RemoteIP).
			Order("create_at DESC").
			Limit(3).
			Find(&recentRecords)

		// 检查最近的3条记录是否都是status=1
		if len(recentRecords) == 3 {
			allFailed := true
			for _, record := range recentRecords {
				if record.Status != 1 {
					allFailed = false
					break
				}
			}
			if allFailed {
				// 添加ban ip记录
				db.Create(&BanIP{
					RemoteIP: authRecord.RemoteIP,
				})
			}
		}
	}
}
