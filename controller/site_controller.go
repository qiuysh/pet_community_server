package controller

import (
	"pet-community/config"
	"pet-community/service"
	"pet-community/types"

	"github.com/gin-gonic/gin"
)

// SiteController 前台站点配置只读接口。
// 与 admin 的 /admin/settings/site 分离：此处只暴露可公开的站点名称、Logo、描述与备案号，
// 不挂鉴权中间件，访客亦可调用（前台标题/Logo/页脚备案号渲染依赖它）。
type SiteController struct {
	configService *service.AdminConfigService
	maps          config.MapsConfig
}

// PublicSiteConfigResponse 前台站点公开配置（含动态定位地图瓦片设置）。
type PublicSiteConfigResponse struct {
	SiteName        string `json:"siteName"`
	SiteLogo        string `json:"siteLogo"`
	SiteDescription string `json:"siteDescription"`
	SiteICP         string `json:"siteICP"`
	MapTileURL      string `json:"mapTileUrl"`
	MapAttribution  string `json:"mapAttribution"`
}

// NewSiteController 构造前台站点配置 controller。
func NewSiteController(configService *service.AdminConfigService, maps config.MapsConfig) *SiteController {
	return &SiteController{configService: configService, maps: maps}
}

// GetSiteConfig 返回站点公开配置（camelCase，与后台接口保持同构）。
func (c *SiteController) GetSiteConfig(ctx *gin.Context) {
	values, err := c.configService.GetSiteConfig()
	if err != nil {
		ctx.JSON(200, types.ErrorResponse(types.CodeSystemError, err.Error()))
		return
	}
	ctx.JSON(200, types.SuccessResponse(PublicSiteConfigResponse{
		SiteName:        values["site_name"],
		SiteLogo:        values["site_logo"],
		SiteDescription: values["site_description"],
		SiteICP:         values["site_icp"],
		MapTileURL:      c.maps.TileURL,
		MapAttribution:  c.maps.Attribution,
	}))
}
