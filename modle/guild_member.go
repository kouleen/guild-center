package modle

import (
	"time"

	"github.com/kouleen/idl/kitex_gen/guild"
)

type GuildMember struct {
	ID         int64      `json:"id,string" gorm:"column:id;primary_key;not null"`
	GuildId    int64      `json:"guildId,string" gorm:"column:guild_id;not null"`
	UserId     int64      `json:"userId" gorm:"column:user_id;not null"`
	Role       *int8      `json:"role" gorm:"column:role;not null;default:1"`
	Status     *int8      `json:"status" gorm:"column:status;not null;default:0"`
	Remark     string     `json:"remark" gorm:"column:remark;default:''"`
	IsDelete   *int8      `json:"isDelete" gorm:"column:is_delete;not null;default:0"`
	CreatedBy  int64      `json:"createdBy,string" gorm:"column:created_by;not null;default:-1"`
	UpdatedBy  int64      `json:"updatedBy,string" gorm:"column:updated_by;not null;default:-1"`
	CreateTime *time.Time `json:"createTime" gorm:"column:create_time;default:CURRENT_TIMESTAMP"`
	UpdateTime *time.Time `json:"updateTime" gorm:"column:update_time;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP"`
}

func (*GuildMember) TableName() string {
	return "guild_member"
}

func (p *GuildMember) ConvertResp() *guild.GuildMemberResponse {
	return &guild.GuildMemberResponse{
		Id:         p.ID,
		GuildId:    p.GuildId,
		UserId:     p.UserId,
		Role:       p.Role,
		Status:     p.Status,
		Remark:     p.Remark,
		IsDelete:   p.IsDelete,
		CreatedBy:  p.CreatedBy,
		UpdatedBy:  p.UpdatedBy,
		CreateTime: p.CreateTime.UnixMilli(),
	}
}
