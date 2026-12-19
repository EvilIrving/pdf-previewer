package pdfdoc

import (
	"container/list"
	"image"
)

type cacheKey struct {
	page int
	dpi  int
}

type cacheEntry struct {
	key   cacheKey
	img   *image.RGBA
	bytes int64
}

type pageCache struct {
	maxEntries int
	maxBytes   int64
	curBytes   int64
	ll         *list.List
	items      map[cacheKey]*list.Element
}

func newPageCache(maxEntries int, maxBytes int64) *pageCache {
	if maxEntries <= 0 {
		maxEntries = 24
	}
	if maxBytes <= 0 {
		maxBytes = 128 * 1024 * 1024
	}
	return &pageCache{
		maxEntries: maxEntries,
		maxBytes:   maxBytes,
		ll:         list.New(),
		items:      make(map[cacheKey]*list.Element, maxEntries),
	}
}

func (c *pageCache) Get(key cacheKey) (*image.RGBA, bool) {
	el, ok := c.items[key]
	if !ok {
		return nil, false
	}
	c.ll.MoveToFront(el)
	return el.Value.(*cacheEntry).img, true
}

func (c *pageCache) Put(key cacheKey, img *image.RGBA) {
	if img == nil {
		return
	}
	size := int64(len(img.Pix))
	if el, ok := c.items[key]; ok {
		entry := el.Value.(*cacheEntry)
		c.curBytes -= entry.bytes
		entry.img = img
		entry.bytes = size
		c.curBytes += size
		c.ll.MoveToFront(el)
	} else {
		entry := &cacheEntry{key: key, img: img, bytes: size}
		el := c.ll.PushFront(entry)
		c.items[key] = el
		c.curBytes += size
	}
	for c.ll.Len() > c.maxEntries || (c.curBytes > c.maxBytes && c.ll.Len() > 1) {
		back := c.ll.Back()
		if back == nil {
			break
		}
		entry := back.Value.(*cacheEntry)
		c.curBytes -= entry.bytes
		delete(c.items, entry.key)
		c.ll.Remove(back)
	}
}

func (c *pageCache) Clear() {
	c.ll.Init()
	clear(c.items)
	c.curBytes = 0
}

func (c *pageCache) Len() int {
	return c.ll.Len()
}
