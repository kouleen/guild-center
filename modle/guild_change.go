package modle

import (
	"time"

	"github.com/kouleen/idl/kitex_gen/guild"
)

type GuildChange struct {
	ID         int64      `json:"id,string" gorm:"column:id;primary_key;not null"`
	MemberId   int64      `json:"memberId,string" gorm:"column:member_id;not null"`
	ChangeType string     `json:"changeType" gorm:"column:change_type;not null"`
	BeforeRole *int8      `json:"beforeRole" gorm:"column:before_role;not null;default:0"`
	AfterRole  *int8      `json:"afterRole" gorm:"column:after_role;not null;default:0"`
	Remark     string     `json:"remark" gorm:"column:remark;default:''"`
	IsDelete   *int8      `json:"isDelete" gorm:"column:is_delete;not null;default:0"`
	CreatedBy  int64      `json:"createdBy,string" gorm:"column:created_by;not null;default:-1"`
	UpdatedBy  int64      `json:"updatedBy,string" gorm:"column:updated_by;not null;default:-1"`
	CreateTime *time.Time `json:"createTime" gorm:"column:create_time;default:CURRENT_TIMESTAMP"`
	UpdateTime *time.Time `json:"updateTime" gorm:"column:update_time;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP"`
}

func (*GuildChange) TableName() string {
	return "guild_change"
}

func (p *GuildChange) ConvertResp() *guild.GuildChangeResponse {
	return &guild.GuildChangeResponse{
		Id:         p.ID,
		MemberId:   p.MemberId,
		ChangeType: p.ChangeType,
		BeforeRole: p.BeforeRole,
		AfterRole:  p.AfterRole,
		Remark:     p.Remark,
		IsDelete:   p.IsDelete,
		CreatedBy:  p.CreatedBy,
		UpdatedBy:  p.UpdatedBy,
		CreateTime: p.CreateTime.UnixMilli(),
	}
}
