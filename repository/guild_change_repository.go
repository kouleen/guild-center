package repository

import (
	"context"

	"github.com/kouleen/common/pkg/mysql"
	"github.com/kouleen/guild-center/modle"
	"github.com/kouleen/guild-center/utils"
	"github.com/kouleen/idl/kitex_gen/guild"
	"gorm.io/gorm"
)

func QueryChangePage(ctx context.Context, req *guild.GuildChangeRequest) (resp []*modle.GuildChange, total int64, err error) {
	query := getGuildChangeQuery(ctx, req)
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

func getGuildChangeQuery(ctx context.Context, req *guild.GuildChangeRequest) *gorm.DB {
	query := mysql.GetReadMysqlDDB().WithContext(ctx).Model(&modle.GuildChange{}).Where("is_delete = 0")
	if req.MemberId != nil {
		query = query.Where("member_id = ?", *req.MemberId)
	}
	if req.GetChangeType() != "" {
		query = query.Where("change_type = ?", req.GetChangeType())
	}
	if req.BeforeRole != nil {
		query = query.Where("before_role = ?", req.GetBeforeRole())
	}
	if req.AfterRole != nil {
		query = query.Where("after_role = ?", req.GetAfterRole())
	}
	return query
}

func QueryChangeList(ctx context.Context, req *guild.GuildChangeRequest) (resp []*modle.GuildChange, err error) {
	query := getGuildChangeQuery(ctx, req)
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

func QueryChangeById(ctx context.Context, id int64) (resp *modle.GuildChange, err error) {
	if err = mysql.GetReadMysqlDDB().WithContext(ctx).Model(&modle.GuildChange{}).First(&resp, id).Error; err != nil {
		return nil, err
	}
	return
}

func CreateChange(ctx context.Context, entity *modle.GuildChange) (err error) {
	return mysql.GetWriteMysqlDDB().WithContext(ctx).Create(entity).Error
}

func UpdateChange(ctx context.Context, entity *modle.GuildChange) (err error) {
	return mysql.GetWriteMysqlDDB().WithContext(ctx).Where("id = ?", entity.ID).Save(entity).Error
}

func BatchDeleteChange(ctx context.Context, idList []int64) (err error) {
	return mysql.GetWriteMysqlDDB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id in (?)", idList).Delete(&modle.GuildChange{}).Error; err != nil {
			return err
		}
		return nil
	})
}
