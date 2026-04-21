package httpServer

import (
	"sync"
)

var (
	dMap   = make(map[string]*DownGroup)
	locker = &sync.RWMutex{}
)

func GetGroupItem(name string) (dItem *DownGroup, exists bool) {
	dItem, exists = getGroupItem(name)
	if exists {
		return
	}

	locker.Lock()
	defer locker.Unlock()

	dItem, exists = dMap[name]
	if exists {
		return
	}

	dItem = CreateDownGroup(name)
	dItem.LoadStatus()
	dMap[name] = dItem

	return dItem, true
}

func getGroupItem(name string) (dItem *DownGroup, exists bool) {
	locker.RLocker()
	defer locker.Unlock()

	dItem, exists = dMap[name]
	return
}
