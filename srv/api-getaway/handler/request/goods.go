package request

type Goods struct {
	Name  string  `form:"name"   binding:"required"`
	Price float32 `form:"price"   binding:"required"`
	Num   int     `form:"num"   binding:"required"`
}
