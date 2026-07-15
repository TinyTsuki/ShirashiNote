package model

// TodoSticky 保存单个待办便签窗口的本地可见状态与外框几何。
type TodoSticky struct {
	TodoID int64 `json:"todo_id"`
	Open   bool  `json:"open"`
	X      int   `json:"x"`
	Y      int   `json:"y"`
	Width  int   `json:"width"`
	Height int   `json:"height"`
}
