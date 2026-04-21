package httpServer

import (
	"context"
	"io/ioutil"
	"lacalServer/common"
	"os"
	"sync"
)

const con_down_path = "F:/storge/DownImg"

type DownItem struct {
	WebName string
	Src     string
	WebUrl  string
	Name    string
}

type DownGroup struct {
	downCh     chan *DownItem
	downStatus map[string]int
	WebUrl     string
	WebName    string
	path       string
	locker     sync.RWMutex
	onc        sync.Once
}

func CreateDownGroup(name string) *DownGroup {
	return &DownGroup{
		downCh:     make(chan *DownItem, 128),
		downStatus: make(map[string]int, 128),
		WebUrl:     "",
		WebName:    name,
		path:       con_down_path + "/" + name,
		locker:     sync.RWMutex{},
		onc:        sync.Once{},
	}
}

func (d *DownGroup) getItemStatus(name string) (status int, exists bool) {
	d.locker.RLocker()
	defer d.locker.RUnlock()

	status, exists = d.downStatus[name]
	return
}

func (d *DownGroup) addItem(item *DownItem) {
	_, exists := d.getItemStatus(item.Name)
	if exists {
		return
	}

	d.locker.Lock()
	defer d.locker.Unlock()

	d.downStatus[item.Name] = 0
	d.downCh <- item
}

func (d *DownGroup) Start(item *DownItem) error {
	err := os.MkdirAll(d.path, os.ModePerm)
	if err != nil {
		return err
	}
	d.onc.Do(func() {

		d.startDownProc(nil)
	})

	d.addItem(item)

	return nil
}

func (d *DownGroup) startDownProc(ctx context.Context) {
	go func() {
		for item := range d.downCh {

			common.HttpDown(item.Src, d.path+"/"+item.Name)

			func() {
				d.locker.RLocker()
				defer d.locker.RUnlock()

				d.downStatus[item.Name] = 2
			}()
		}
	}()
}

func (d *DownGroup) GetStatus() []map[string]interface{} {
	d.locker.RLocker()
	defer d.locker.RUnlock()

	list := make([]map[string]interface{}, 0, len(d.downStatus))
	for name, stat := range d.downStatus {
		tempMap := make(map[string]interface{}, 2)
		tempMap["Name"] = name
		tempMap["Status"] = stat
		list = append(list, tempMap)
	}

	return list
}

func (d *DownGroup) LoadStatus() {
	_, err := os.Stat(d.path)
	if err != nil {
		return
	}

	list, err := ioutil.ReadDir(d.path)
	if err != nil {
		return
	}

	d.locker.Lock()
	defer d.locker.Unlock()

	for _, itm := range list {
		d.downStatus[itm.Name()] = 2
	}
}
