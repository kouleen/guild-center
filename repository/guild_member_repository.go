package repository

import (
	"context"

	"github.com/kouleen/common/pkg/mysql"
	"github.com/kouleen/guild-center/modle"
	"github.com/kouleen/guild-center/utils"
	"github.com/kouleen/idl/kitex_gen/guild"
	"gorm.io/gorm"
)

func QueryMemberPage(ctx context.Context, req *guild.GuildMemberRequest) (resp []*modle.GuildMember, total int64, err error) {
	query := getGuildMemberQuery(ctx, req)
	if req.Params != nil {
		if req.GetParams().GetBeginTime() != "" && req.GetParams().GetEndTime() != "" {
			startUTC, endUTC, err := utils.DateToLocalRange(req.GetParams().GetBeginTime(), req.GetParams().GetEndTime())
			if err != nil {
				return nil, 0, err
			}
			query = query.Where("create_time between ? and ?", startUTC, endUTC)
		}
	}
	if err = query.Count(&total).Error; err != nil || total == 0 {
		return
	}
	query = query.Order("create_time desc,id desc")
	i := (req.GetCurrent() - 1) * req.GetSize()
	if err = query.Offset(int(i)).Limit(int(req.GetSize())).Find(&resp).Error; err != nil {
		return
	}
	return
}

func getGuildMemberQuery(ctx context.Context, req *guild.GuildMemberRequest) *gorm.DB {
	query := mysql.GetReadMysqlDDB().WithContext(ctx).Model(&modle.GuildMember{}).Where("is_delete = ?", 0)
	if req.GuildId != nil {
		query = query.Where("guild_id = ?", req.GuildId)
	}
	if req.UserId != nil {
		query = query.Where("user_id = ?", req.UserId)
	}
	if req.Role != nil {
		query = query.Where("role = ?", req.GetRole())
	}
	if req.Status != nil {
		query = query.Where("status = ?", req.Status)
	}
	return query
}

func QueryMemberList(ctx context.Context, req *guild.GuildMemberRequest) (resp []*modle.GuildMember, err error) {
	query := getGuildMemberQuery(ctx, req)
	if req.Params != nil {
		if req.GetParams().GetBeginTime() != "" && req.GetParams().GetEndTime() != "" {
			startUTC, endUTC, err := utils.DateToLocalRange(req.GetParams().GetBeginTime(), req.GetParams().GetEndTime())
			if err != nil {
				return nil, err
			}
			query = query.Where("create_time between ? and ?", startUTC, endUTC)
		}
	}
	query = query.Order("create_time desc")
	if err = query.Find(&resp).Error; err != nil {
		return
	}
	return
}

func QueryMemberById(ctx context.Context, id int64) (resp *modle.GuildMember, err error) {
	if err = mysql.GetReadMysqlDDB().WithContext(ctx).Model(&modle.GuildMember{}).First(&resp, id).Error; err != nil {
		return nil, err
	}
	return
}

func QueryMemberByIdList(ctx context.Context, idList []int64) (resp []*modle.GuildMember, err error) {
	if err = mysql.GetReadMysqlDDB().WithContext(ctx).Model(&modle.GuildMember{}).Where("id in (?)", idList).Find(&resp).Error; err != nil {
		return nil, err
	}
	return
}

func CreateMember(ctx context.Context, entity *modle.GuildMember) error {
	return mysql.GetWriteMysqlDDB().WithContext(ctx).Create(entity).Error
}

func UpdateMember(ctx context.Context, entity *modle.GuildMember) error {
	return mysql.GetWriteMysqlDDB().WithContext(ctx).Where("id = ?", entity.ID).Save(entity).Error
}

func BatchDeleteMember(ctx context.Context, idList []int64) error {
	return mysql.GetWriteMysqlDDB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id in (?)", idList).Delete(&modle.GuildMember{}).Error; err != nil {
			return err
		}
		return nil
	})
}
