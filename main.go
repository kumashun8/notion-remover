package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
)

func getCompletedTasks() []string {
	url := fmt.Sprintf("https://api.notion.com/v1/databases/%s/query", os.Getenv("NOTION_DATABASE_ID"))

	deleteAll := os.Getenv("DELETE_ALL") == "true"

	var filter map[string]interface{}

	if deleteAll {
		// Delete all completed tasks regardless of edit time
		filter = map[string]interface{}{
			"filter": map[string]interface{}{
				"property": "ステータス",
				"status": map[string]interface{}{
					"equals": "完了",
				},
			},
		}
	} else {
		// Calculate the date one week ago
		oneWeekAgo := time.Now().AddDate(0, 0, -7).Format("2006-01-02T15:04:05.000Z")

		// Filter for completed tasks that haven't been edited in over a week
		filter = map[string]interface{}{
			"filter": map[string]interface{}{
				"and": []interface{}{
					map[string]interface{}{
						"property": "ステータス",
						"status": map[string]interface{}{
							"equals": "完了",
						},
					},
					map[string]interface{}{
						"timestamp": "last_edited_time",
						"last_edited_time": map[string]interface{}{
							"before": oneWeekAgo,
						},
					},
				},
			},
		}
	}

	jsonData, err := json.Marshal(filter)
	if err != nil {
		log.Fatal("Error marshaling filter:", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Fatal("Error creating request:", err)
	}

	req.Header.Set("Authorization", "Bearer "+os.Getenv("NOTION_INTEGRATION_KEY"))
	req.Header.Set("Notion-Version", "2022-06-28")
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Fatal("Error making request:", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal("Error reading response:", err)
	}

	if resp.StatusCode != http.StatusOK {
		log.Printf("Error: Status code %d", resp.StatusCode)
		log.Printf("Response: %s", string(body))
		return nil
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		log.Fatal("Error parsing JSON:", err)
	}

	results, ok := result["results"].([]interface{})
	if !ok {
		log.Fatal("Could not parse results")
	}

	if deleteAll {
		fmt.Printf("\n完了タスク数: %d (全件削除モード)\n", len(results))
	} else {
		oneWeekAgo := time.Now().AddDate(0, 0, -7).Format("2006-01-02T15:04:05.000Z")
		fmt.Printf("\n1週間以上前に完了したタスク数: %d\n", len(results))
		fmt.Printf("基準日時: %s\n", oneWeekAgo)
	}
	fmt.Println("==================================================")

	var pageIDs []string

	for i, item := range results {
		page := item.(map[string]interface{})

		// Get page ID
		pageID, _ := page["id"].(string)
		if pageID != "" {
			pageIDs = append(pageIDs, pageID)
		}

		// Get last_edited_time
		lastEdited, _ := page["last_edited_time"].(string)

		properties := page["properties"].(map[string]interface{})

		taskName := ""
		if titleProp, ok := properties["タスク名"].(map[string]interface{}); ok {
			if titleArray, ok := titleProp["title"].([]interface{}); ok && len(titleArray) > 0 {
				if firstTitle, ok := titleArray[0].(map[string]interface{}); ok {
					if plainText, ok := firstTitle["plain_text"].(string); ok {
						taskName = plainText
					}
				}
			}
		}

		fmt.Printf("\nタスク %d:\n", i+1)
		fmt.Printf("  ID: %s\n", pageID)
		fmt.Printf("  名前: %s\n", taskName)
		fmt.Printf("  最終編集日時: %s\n", lastEdited)

		if statusProp, ok := properties["ステータス"].(map[string]interface{}); ok {
			if status, ok := statusProp["status"].(map[string]interface{}); ok {
				if name, ok := status["name"].(string); ok {
					fmt.Printf("  ステータス: %s\n", name)
				}
			}
		}

		if priorityProp, ok := properties["優先度"].(map[string]interface{}); ok {
			if selectProp, ok := priorityProp["select"].(map[string]interface{}); ok {
				if name, ok := selectProp["name"].(string); ok {
					fmt.Printf("  優先度: %s\n", name)
				}
			}
		}

		if dueDateProp, ok := properties["期日"].(map[string]interface{}); ok {
			if dateProp, ok := dueDateProp["date"].(map[string]interface{}); ok {
				if start, ok := dateProp["start"].(string); ok {
					fmt.Printf("  期日: %s\n", start)
				}
			}
		}
	}

	if len(results) == 0 {
		fmt.Println("\n1週間以内に完了したはありません。")
	}

	return pageIDs
}

func deletePage(pageID string) error {
	url := fmt.Sprintf("https://api.notion.com/v1/pages/%s", pageID)

	payload := map[string]interface{}{
		"archived": true,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("error marshaling payload: %v", err)
	}

	req, err := http.NewRequest("PATCH", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("Authorization", "Bearer "+os.Getenv("NOTION_INTEGRATION_KEY"))
	req.Header.Set("Notion-Version", "2022-06-28")
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("error making request: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("error reading response: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("error: status code %d, response: %s", resp.StatusCode, string(body))
	}

	return nil
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("WARN: No .env file found")
	}

	pageIDs := getCompletedTasks()

	if len(pageIDs) > 0 {
		fmt.Println("\n==================================================")
		fmt.Println("削除処理を開始します...")

		for _, pageID := range pageIDs {
			fmt.Printf("削除中: %s ... ", pageID)
			err := deletePage(pageID)
			if err != nil {
				fmt.Printf("失敗: %v\n", err)
			} else {
				fmt.Println("成功")
			}
		}

		fmt.Println("\n削除処理が完了しました。")
	} else {
		fmt.Println("\n削除するタスクがありません。")
	}
}
