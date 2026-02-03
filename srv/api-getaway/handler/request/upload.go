package request

type Upload struct {
	Address string `form:"address"   binding:"required"`
}
