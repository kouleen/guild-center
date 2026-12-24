package repository

import (
	"context"

	"github.com/kouleen/common/pkg/mysql"
	"github.com/kouleen/guild-center/modle"
	"github.com/kouleen/guild-center/utils"
	"github.com/kouleen/idl/kitex_gen/guild"
	"gorm.io/gorm"
)

func QueryHeaderPage(ctx context.Context, req *guild.GuildHeaderRequest) (resp []*modle.GuildHeader, total int64, err error) {
	query := getGuildHeaderQuery(ctx, req)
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

func getGuildHeaderQuery(ctx context.Context, req *guild.GuildHeaderRequest) *gorm.DB {
	query := mysql.GetReadMysqlDDB().WithContext(ctx).Model(&modle.GuildHeader{}).Where("is_delete = ?", 0)
	if req.GuildNumber != nil {
		query = query.Where("guild_number = ?", req.GuildNumber)
	}
	if req.GuildType != nil {
		query = query.Where("guild_type = ?", req.GetGuildType())
	}
	if req.Status != nil {
		query = query.Where("status = ?", req.Status)
	}
	if req.GetFlowNo() != "" {
		query = query.Where("flow_no like ?", req.GetFlowNo()+"%")
	}
	if req.GetGuildName() != "" {
		query = query.Where("guild_name like ?", req.GetGuildName()+"%")
	}
	if req.GetGuildIntro() != "" {
		query = query.Where("guild_intro like ?", "%"+req.GetGuildIntro()+"%")
	}
	return query
}

func QueryHeaderList(ctx context.Context, req *guild.GuildHeaderRequest) (resp []*modle.GuildHeader, err error) {
	query := getGuildHeaderQuery(ctx, req)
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

func QueryHeaderById(ctx context.Context, id int64) (resp *modle.GuildHeader, err error) {
	if err = mysql.GetReadMysqlDDB().WithContext(ctx).Model(&modle.GuildHeader{}).First(&resp, id).Error; err != nil {
		return nil, err
	}
	return
}

func QueryHeaderByFlowNo(ctx context.Context, flowNo string) (resp *modle.GuildHeader, err error) {
	if err = mysql.GetReadMysqlDDB().WithContext(ctx).Model(&modle.GuildHeader{}).Where("flow_no = ?", flowNo).Take(&resp).Error; err != nil {
		return nil, err
	}
	return
}

func QueryHeaderByIdList(ctx context.Context, idList []int64) (resp []*modle.GuildHeader, err error) {
	if err = mysql.GetReadMysqlDDB().WithContext(ctx).Model(&modle.GuildHeader{}).Where("id in (?)", idList).Find(&resp).Error; err != nil {
		return nil, err
	}
	return
}

func CreateHeader(ctx context.Context, entity *modle.GuildHeader) error {
	return mysql.GetWriteMysqlDDB().WithContext(ctx).Create(entity).Error
}

func UpdateHeader(ctx context.Context, entity *modle.GuildHeader) error {
	return mysql.GetWriteMysqlDDB().WithContext(ctx).Where("id = ?", entity.ID).Save(entity).Error
}

func BatchUpdateHeader(ctx context.Context, entityList []*modle.GuildHeader) (err error) {
	return mysql.GetWriteMysqlDDB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, header := range entityList {
			if err = tx.Model(&modle.GuildHeader{}).Where("id = ?", header.ID).Save(header).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
