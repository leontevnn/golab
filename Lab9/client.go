package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	baseURL   = "http://127.0.0.1:8080"
	tokenFile = ""
	client    = &http.Client{Timeout: 10 * time.Second}
)

func init() {
	if v := os.Getenv("LAB9_SERVER"); v != "" {
		baseURL = v
	}
	usr, err := user.Current()
	if err == nil {
		tokenFile = filepath.Join(usr.HomeDir, ".lab9_token")
	} else {
		tokenFile = ".lab9_token"
	}
}

type User struct {
	ID       int    `json:"id,omitempty"`
	Username string `json:"username"`
	Email    string `json:"email"`
	FullName string `json:"full_name"`
}

type authResp struct {
	Token string `json:"token"`
}

func saveToken(token string) error {
	return ioutil.WriteFile(tokenFile, []byte(token), 0600)
}

func loadToken() (string, error) {
	b, err := ioutil.ReadFile(tokenFile)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(b)), nil
}

func doRequest(ctx context.Context, method, path string, body io.Reader, auth bool) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, baseURL+path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if auth {
		tok, err := loadToken()
		if err != nil {
			return nil, errors.New("auth token not found: please login first")
		}
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	return client.Do(req)
}

func parseJSONBody(r io.Reader, v interface{}) error {
	dec := json.NewDecoder(r)
	return dec.Decode(v)
}

func prettyPrint(v interface{}) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Println(string(b))
}

func loginFlow(reader *bufio.Reader) {
	fmt.Print("Имя пользователя: ")
	username := readLine(reader)
	fmt.Print("Пароль: ")
	password := readLine(reader)

	creds := map[string]string{"Имя пользователя": username, "Пароль": password}
	b, _ := json.Marshal(creds)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	resp, err := doRequest(ctx, "POST", "/auth/login", strings.NewReader(string(b)), false)
	if err != nil {
		fmt.Println("Ошибка запроса:", err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		fmt.Printf("Ошибка авторизации: %d %s\n", resp.StatusCode, string(body))
		return
	}
	var ar authResp
	if err := parseJSONBody(resp.Body, &ar); err != nil {
		fmt.Println("Ошибка разбора ответа:", err)
		return
	}
	if err := saveToken(ar.Token); err != nil {
		fmt.Println("Не удалось сохранить токен:", err)
		return
	}
	fmt.Println("Успешно: токен сохранён.")
}

func listUsers() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	resp, err := doRequest(ctx, "GET", "/users", nil, true)
	if err != nil {
		fmt.Println("Ошибка запроса:", err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		fmt.Printf("Ошибка: %d %s\n", resp.StatusCode, string(body))
		return
	}
	var users []User
	if err := parseJSONBody(resp.Body, &users); err != nil {
		fmt.Println("Ошибка разбора ответа:", err)
		return
	}
	prettyPrint(users)
}

func getUser(reader *bufio.Reader) {
	fmt.Print("ID пользователя: ")
	idStr := readLine(reader)
	id := strings.TrimSpace(idStr)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	resp, err := doRequest(ctx, "GET", "/users/"+id, nil, true)
	if err != nil {
		fmt.Println("Ошибка запроса:", err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		fmt.Printf("Ошибка: %d %s\n", resp.StatusCode, string(body))
		return
	}
	var u User
	if err := parseJSONBody(resp.Body, &u); err != nil {
		fmt.Println("Ошибка разбора ответа:", err)
		return
	}
	prettyPrint(u)
}

func createUser(reader *bufio.Reader) {
	u := User{}
	fmt.Print("Имя пользователя: ")
	u.Username = readLine(reader)
	fmt.Print("Почта: ")
	u.Email = readLine(reader)
	fmt.Print("Полное имя: ")
	u.FullName = readLine(reader)
	b, _ := json.Marshal(u)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	resp, err := doRequest(ctx, "POST", "/users", strings.NewReader(string(b)), true)
	if err != nil {
		fmt.Println("Ошибка запроса:", err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		fmt.Printf("Ошибка: %d %s\n", resp.StatusCode, string(body))
		return
	}
	var created User
	if err := parseJSONBody(resp.Body, &created); err != nil {
		fmt.Println("Ошибка разбора ответа:", err)
		return
	}
	fmt.Println("Создан пользователь:")
	prettyPrint(created)
}

func updateUser(reader *bufio.Reader) {
	fmt.Print("ID для обновления: ")
	id := readLine(reader)
	u := User{}
	fmt.Print("Новое имя пользователя (по умолчанию не изменяется при пустом значении): ")
	u.Username = readLine(reader)
	fmt.Print("Новая почта (по умолчанию не изменяется при пустом значении): ")
	u.Email = readLine(reader)
	fmt.Print("Новое полное имя (по умолчанию не изменяется при пустом значении): ")
	u.FullName = readLine(reader)
	b, _ := json.Marshal(u)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	resp, err := doRequest(ctx, "PUT", "/users/"+strings.TrimSpace(id), strings.NewReader(string(b)), true)
	if err != nil {
		fmt.Println("Ошибка запроса:", err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		fmt.Printf("Ошибка: %d %s\n", resp.StatusCode, string(body))
		return
	}
	var updated User
	if err := parseJSONBody(resp.Body, &updated); err != nil {
		fmt.Println("Ошибка разбора ответа:", err)
		return
	}
	fmt.Println("Обновлён пользователь:")
	prettyPrint(updated)
}

func deleteUser(reader *bufio.Reader) {
	fmt.Print("ID для удаления: ")
	id := readLine(reader)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	resp, err := doRequest(ctx, "DELETE", "/users/"+strings.TrimSpace(id), nil, true)
	if err != nil {
		fmt.Println("Ошибка запроса:", err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		fmt.Printf("Ошибка: %d %s\n", resp.StatusCode, string(body))
		return
	}
	fmt.Println("Пользователь удалён.")
}

// --- Multiple clients simulation ---
func runConcurrentClients(reader *bufio.Reader) {
	fmt.Print("Какое количество клиентов запустить? ")
	nStr := readLine(reader)
	n, err := strconv.Atoi(strings.TrimSpace(nStr))
	if err != nil || n <= 0 {
		fmt.Println("Неверное число")
		return
	}

	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func(id int) {
			defer wg.Done()
			ctx := context.Background()
			resp, err := doRequest(ctx, "GET", "/users", nil, true)
			if err != nil {
				fmt.Printf("Client %d: list err: %v\n", id, err)
				return
			}
			io.Copy(ioutil.Discard, resp.Body)
			resp.Body.Close()

			u := User{Username: fmt.Sprintf("sim%d-%d", id, time.Now().UnixNano()%10000), Email: "sim@example.com", FullName: "Sim User"}
			b, _ := json.Marshal(u)
			resp, err = doRequest(ctx, "POST", "/users", strings.NewReader(string(b)), true)
			if err != nil {
				fmt.Printf("Client %d: create err: %v\n", id, err)
				return
			}
			var created User
			if resp.StatusCode == http.StatusCreated || resp.StatusCode == http.StatusOK {
				parseJSONBody(resp.Body, &created)
			}
			resp.Body.Close()

			if created.ID != 0 {
				resp, err = doRequest(ctx, "DELETE", fmt.Sprintf("/users/%d", created.ID), nil, true)
				if err != nil {
					fmt.Printf("Client %d: delete err: %v\n", id, err)
					return
				}
				io.Copy(ioutil.Discard, resp.Body)
				resp.Body.Close()
			}
		}(i + 1)
	}
	wg.Wait()
	fmt.Println("Параллельное моделирование завершено")
}

func readLine(r *bufio.Reader) string {
	line, _ := r.ReadString('\n')
	return strings.TrimSpace(line)
}

func printMenu() {
	fmt.Println("\n" + strings.Repeat("=", 50))
	fmt.Println("                Go Client Programm    ")
	fmt.Println(strings.Repeat("=", 50))
	fmt.Println("1. Авторизоваться (получить токен)")
	fmt.Println("2. Список пользователей")
	fmt.Println("3. Найти пользователя ID")
	fmt.Println("4. Создать пользователя")
	fmt.Println("5. Обновить пользователя")
	fmt.Println("6. Удалить пользователя")
	fmt.Println("7. Запуск параллельных клиентов")
	fmt.Println("8. Установить URL сервера (текущий: ", baseURL, ")")
	fmt.Println("9. Выход")
	fmt.Print("Выберите опцию (1-9): ")
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	for {
		printMenu()
		choice := readLine(reader)
		switch choice {
		case "1":
			loginFlow(reader)
		case "2":
			listUsers()
		case "3":
			getUser(reader)
		case "4":
			createUser(reader)
		case "5":
			updateUser(reader)
		case "6":
			deleteUser(reader)
		case "7":
			runConcurrentClients(reader)
		case "8":
			fmt.Print("New server URL (e.g. http://127.0.0.1:8080): ")
			u := readLine(reader)
			if u != "" {
				baseURL = u
			}
		case "9":
			fmt.Println("Выход")
			return
		default:
			fmt.Println("Неверный выбор")
		}
	}
}
