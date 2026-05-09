// region 领域模型
package model

import "time"

type Todo struct {
	ID        int64
	Title     string
	Detail    string
	Priority  int
	Done      bool
	DueAt     *time.Time
	ItemColor string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// endregion 领域模型
