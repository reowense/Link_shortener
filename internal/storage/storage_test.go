package storage

import (
	"context"
	"fmt"
	"sync"
	"testing"
)

func TestStorageConcurrentSave(t *testing.T) {

	stor := NewMemory()
	const goCount = 100

	var wg sync.WaitGroup

	resCode := make([]string, goCount)
	resLink := make([]string, goCount)
	for i := 0; i < goCount; i++ {
		wg.Add(1)
		link := fmt.Sprintf("https://example.com/%d", i)
		go func() {
			defer wg.Done()
			var err error
			resCode[i], err = stor.Save(context.Background(), link)
			if err != nil {
				t.Errorf("ошибка сохранения ссылки %s: %v", link, err)
			}
			resLink[i] = link
		}()

	}
	wg.Wait()

	resCodeChek := make(map[string]struct{})

	for i := range resCode {
		if resCode[i] == "" {
			t.Errorf("Код пуст | Номер %d", i)
			continue
		}
		_, ok := resCodeChek[resCode[i]]
		if ok {
			t.Errorf("Найден повторный код  %d! %q", i, resCode[i])
		}

		value, ok, err := stor.Get(context.Background(), resCode[i])
		if err != nil {
			t.Errorf("ошибка получения ссылки %s: %v", value, err)
		}
		if value != resLink[i] {
			t.Errorf("Ожидали %q  | Получили %q", resLink[i], value)
		}
		if !ok {
			t.Errorf("Ссылка не найдена %q номер %d", resCode[i], i)
		}

		resCodeChek[resCode[i]] = struct{}{}
	}

	if goCount != len(resCodeChek) {
		t.Errorf("Не все прошли")
	}
}
