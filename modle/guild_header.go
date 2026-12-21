package modle

import (
	"time"

	"github.com/kouleen/idl/kitex_gen/guild"
)

const (
	PREPARE  int8 = iota // 待提交
	REVIEW               // 审批中
	APPROVED             // 已审批
	REJECTED             // 被驳回
	CLOSED               // 已关闭
)

type GuildHeader struct {
	ID          int64      `json:"id,string" gorm:"column:id;primary_key;not null"`
	GuildNumber int64      `json:"guildNumber,string" gorm:"column:guild_number;not null"`
	GuildName   string     `json:"guildName" gorm:"column:guild_name;not null"`
	GuildLogo   string     `json:"guildLogo" gorm:"column:guild_logo;not null"`
	GuildType   *int8      `json:"guildType" gorm:"column:guild_type;not null;default:1"`
	Slogan      string     `json:"slogan" gorm:"column:slogan;not null"`
	GuildIntro  string     `json:"guildIntro" gorm:"column:guild_intro;not null;default:''"`
	Status      *int8      `json:"status" gorm:"column:status;not null;default:0"`
	FlowNo      string     `json:"flowNo" gorm:"column:flow_no;default:''"`
	Remark      string     `json:"remark" gorm:"column:remark;default:''"`
	IsDelete    *int8      `json:"isDelete" gorm:"column:is_delete;not null;default:0"`
	CreatedBy   int64      `json:"createdBy,string" gorm:"column:created_by;not null;default:-1"`
	UpdatedBy   int64      `json:"updatedBy,string" gorm:"column:updated_by;not null;default:-1"`
	CreateTime  *time.Time `json:"createTime" gorm:"column:create_time;default:CURRENT_TIMESTAMP"`
	UpdateTime  *time.Time `json:"updateTime" gorm:"column:update_time;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP"`
}

func (*GuildHeader) TableName() string {
	return "guild_header"
}

func (p *GuildHeader) ConvertResp() *guild.GuildHeaderResponse {
	return &guild.GuildHeaderResponse{
		Id:          p.ID,
		GuildNumber: p.GuildNumber,
		GuildName:   p.GuildName,
		GuildLogo:   p.GuildLogo,
		GuildType:   p.GuildType,
		Slogan:      p.Slogan,
		GuildIntro:  p.GuildIntro,
		Status:      p.Status,
		FlowNo:      p.FlowNo,
		Remark:      p.Remark,
		IsDelete:    p.IsDelete,
		CreatedBy:   p.CreatedBy,
		UpdatedBy:   p.UpdatedBy,
		CreateTime:  p.CreateTime.UnixMilli(),
	}
}
