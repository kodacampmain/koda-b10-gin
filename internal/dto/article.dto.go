package dto

type ArticleQuery struct {
	Q    string   `form:"q"`
	Page int      `form:"page"`
	Tags []string `form:"tags"`
}
