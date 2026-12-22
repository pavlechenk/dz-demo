package api_test

import (
	"json-cloud-cli/api"
	"json-cloud-cli/config"
	"strings"
	"testing"
	"github.com/joho/godotenv"
)

// setupClient инициализирует API-клиент для каждого независимого теста
func setupClient(t *testing.T) *api.Client {
	t.Helper()

	// Подгружаем .env из корня проекта (так как тест запускается из папки api/)
	_ = godotenv.Load("../.env")

	cfg := config.NewConfig("API_KEY", "ACCESS_KEY")
	return api.NewClient("https://jsonbin.io", *cfg)
}

// createTempBin создает изолированный bin и регистрирует его автоматическое удаление после теста
func createTempBin(t *testing.T, client *api.Client, name string) string {
	t.Helper()

	initialData := []byte(`{"status": "initial"}`)
	bin, err := client.CreateBin(initialData, name)
	if err != nil {
		t.Fatalf("не удалось создать временный bin: %v", err)
	}

	// Гарантируем удаление bin после завершения теста (даже если тест упадет)
	t.Cleanup(func() {
		if delErr := client.DeleteBin(bin.Id); delErr != nil {
			t.Logf("предупреждение: не удалось удалить временный bin %s: %v", bin.Id, delErr)
		}
	})

	return bin.Id
}

// 1. Тест на создание bin
func TestCreateBin(t *testing.T) {
	client := setupClient(t)

	bin, err := client.CreateBin([]byte(`{"hello": "world"}`), "test-create-bin")
	if err != nil {
		t.Fatalf("ожидалось успешное создание bin, получена ошибка: %v", err)
	}
	if bin == nil || bin.Id == "" {
		t.Fatal("ожидался непустой объект bin с заполненным Id")
	}

	// Удаляем созданный bin по окончании теста
	t.Cleanup(func() {
		if delErr := client.DeleteBin(bin.Id); delErr != nil {
			t.Logf("не удалось удалить bin %s: %v", bin.Id, delErr)
		}
	})
}

// 2. Тест на получение созданной bin
func TestGetBin(t *testing.T) {
	client := setupClient(t)
	id := createTempBin(t, client, "test-get-bin")

	got, err := client.GetBin(id)
	if err != nil {
		t.Fatalf("ошибка при получении bin %s: %v", id, err)
	}
	if !strings.Contains(got, `"initial"`) {
		t.Errorf("ожидалось содержимое с \"initial\", получено: %s", got)
	}
}

// 3. Тест на обновление bin
func TestUpdateBin(t *testing.T) {
	client := setupClient(t)
	id := createTempBin(t, client, "test-update-bin")

	updatedData := []byte(`{"status": "updated"}`)
	if err := client.UpdateBin(id, updatedData); err != nil {
		t.Fatalf("ошибка при обновлении bin %s: %v", id, err)
	}

	// Проверяем, что данные на сервере действительно обновились
	got, err := client.GetBin(id)
	if err != nil {
		t.Fatalf("ошибка при получении обновленного bin %s: %v", id, err)
	}
	if !strings.Contains(got, `"updated"`) {
		t.Errorf("ожидалось обновленное содержимое с \"updated\", получено: %s", got)
	}
}

// 4. Тест на удаление bin
func TestDeleteBin(t *testing.T) {
	client := setupClient(t)

	// Создаем bin напрямую (без t.Cleanup), так как удаление — цель этого теста
	bin, err := client.CreateBin([]byte(`{"temp": true}`), "test-delete-bin")
	if err != nil {
		t.Fatalf("не удалось создать bin для теста удаления: %v", err)
	}

	// Удаляем bin
	if err := client.DeleteBin(bin.Id); err != nil {
		t.Fatalf("ошибка при удалении bin %s: %v", bin.Id, err)
	}

	// Проверяем, что после удаления bin больше не существует
	if _, err := client.GetBin(bin.Id); err == nil {
		t.Errorf("ожидалась ошибка при запросе удаленного bin %s, но получено nil", bin.Id)
	}
}
