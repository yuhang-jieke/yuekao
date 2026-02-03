package request

type Send struct {
	Name string `form:"name"   binding:"required"`
}
