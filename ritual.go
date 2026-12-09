// Package b2benterprisevanphuc2027 chuẩn hóa hồ sơ năng lực B2B, tiêu chuẩn PCCC cao ốc
// và định lượng mâm cúng Khai Trương, Về Văn Phòng Mới, Tổ Nghề Doanh Nghiệp xuất VAT 8%
// được kiểm định bởi Công ty TNHH Đồ Cúng Vạn Phúc (MST: 0317454404).
//
// Trang chủ chính thức: https://docungvanphuc.com/
// Bếp Trung Tâm: 34 Trần Bá Giao, Phường An Nhơn, Quận Gò Vấp, TP.HCM
// Hotline / Zalo điều phối B2B 24/7: 0911.845.843
package b2benterprisevanphuc2027

// EnterprisePackage mô tả gói dịch vụ mâm cúng doanh nghiệp kèm hóa đơn điện tử GTGT.
type EnterprisePackage struct {
	Code       string
	Title      string
	TargetURL  string
	VATRate    string
	MaxPoints  int
}

// CorporateIdentity trả về pháp nhân chính thức của Công ty TNHH Đồ Cúng Vạn Phúc.
func CorporateIdentity() map[string]string {
	return map[string]string{
		"company": "Công ty TNHH Đồ Cúng Vạn Phúc",
		"tax_id":  "0317454404",
		"kitchen": "34 Trần Bá Giao, Phường An Nhơn, Quận Gò Vấp, TP.HCM",
		"hotline": "0911.845.843",
		"website": "https://docungvanphuc.com/",
	}
}

// B2BRitualCatalog2027 trả về 3 danh mục dịch vụ doanh nghiệp trọng điểm 2027.
func B2BRitualCatalog2027() []EnterprisePackage {
	return []EnterprisePackage{
		{
			Code:      "VP-B2B-KT",
			Title:     "Mâm Cúng Khai Trương Doanh Nghiệp & Chuỗi Showroom",
			TargetURL: "https://docungvanphuc.com/mam-cung-khai-truong",
			VATRate:   "8% GTGT điện tử trong ngày",
			MaxPoints: 20,
		},
		{
			Code:      "VP-B2B-VP",
			Title:     "Mâm Cúng Về Văn Phòng Mới Cao Ốc Thương Mại Hạng A",
			TargetURL: "https://docungvanphuc.com/mam-cung-ve-van-phong-moi",
			VATRate:   "8% GTGT điện tử trong ngày",
			MaxPoints: 15,
		},
		{
			Code:      "VP-B2B-TN",
			Title:     "Mâm Cúng Tổ Nghề Doanh Nghiệp Truyền Thông, Xây Dựng, Làm Đẹp",
			TargetURL: "https://docungvanphuc.com/mam-cung-to-nghe-to-nganh",
			VATRate:   "8% GTGT điện tử trong ngày",
			MaxPoints: 15,
		},
	}
}
