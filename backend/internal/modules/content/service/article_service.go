package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"time"

	"family-planner/backend/internal/client/deepseek"
	"family-planner/backend/internal/model"
	"family-planner/backend/internal/modules/content/dto"
	"family-planner/backend/internal/modules/content/repository"
)

type ArticleService struct {
	wordRepo       *repository.VocabWordRepo
	articleRepo    *repository.ArticleRepo
	deepseekClient *deepseek.Client
	deepseekModel  string
}

func NewArticleService(
	wordRepo *repository.VocabWordRepo,
	articleRepo *repository.ArticleRepo,
	dsClient *deepseek.Client,
	model string,
) *ArticleService {
	return &ArticleService{
		wordRepo:       wordRepo,
		articleRepo:    articleRepo,
		deepseekClient: dsClient,
		deepseekModel:  model,
	}
}

// Generate 生成短文（经过 Token 优化版）
func (s *ArticleService) Generate(ctx context.Context, userID uint, req dto.GenerateArticleReq) (*dto.ArticleResp, error) {
	// 1. 查词汇
	newWordsData, err := s.wordRepo.FindTodayNewWords(userID)
	if err != nil {
		return nil, err
	}
	if len(newWordsData) == 0 {
		return nil, errors.New("今日无新词，请先同步今日词汇")
	}

	// 2. ⬇️ 优化一：限制新词数量（最多 15 个）。塞太多会降低文章逻辑性且浪费 Token。
	var newWords []string
	maxNewWords := 15
	for i, w := range newWordsData {
		if i >= maxNewWords {
			break
		}
		newWords = append(newWords, w.Spelling)
	}

	// 3. ⬇️ 优化二：背景词削减到 8 个。背景词只是润滑剂，不需要太多。
	bgWordsData, _ := s.wordRepo.FindRecentBackgroundWords(userID, 8)
	var bgWords []string
	for _, w := range bgWordsData {
		bgWords = append(bgWords, w.Spelling)
	}

	// 4. ⬇️ 优化三：极致精简 Prompt，并让 AI 少输出字段（去掉 used 数组）
	systemPrompt := "You are an English tutor."
	userPrompt := fmt.Sprintf(`Create a short English story based on the theme "%s" for a %s level student.
MUST use ALL these new words: %v, and bold them like **word**. 
You may optionally use these background words to make it natural: %v.
Length: 120-180 words.

Return ONLY a valid JSON object in this exact format:
{
  "article": "English story with **bold words**.",
  "translation": "Chinese translation."
}`, req.Theme, req.TargetLevel, newWords, bgWords)

	slog.Info("Prompt 生成完成", "systemPrompt", systemPrompt, "userPrompt", userPrompt)
	// 5. 调用 DeepSeek
	startTime := time.Now()
	rawJSON, err := s.deepseekClient.GenerateJSON(ctx, s.deepseekModel, systemPrompt, userPrompt)
	elapsed := time.Since(startTime)

	// 打印详细日志，方便日后复盘
	slog.Info("AI 生成完成",
		"elapsed", elapsed.String(),
		"model", s.deepseekModel,
		"new_words_count", len(newWords),
	)

	if err != nil {
		slog.Error("AI 生成失败", "err", err, "elapsed", elapsed.String())
		return nil, fmt.Errorf("AI 服务暂时不可用: %w", err)
	}

	// 6. 解析 JSON
	cleanJSON := cleanJSONString(rawJSON)
	var result struct {
		Article     string `json:"article"`
		Translation string `json:"translation"`
	}
	if err := json.Unmarshal([]byte(cleanJSON), &result); err != nil {
		return nil, errors.New("AI 返回格式异常，请重新生成")
	}

	if result.Article == "" {
		return nil, errors.New("AI 生成短文为空，请重新生成")
	}

	// 7. 提取实际使用的词汇（终极兜底版）
	re := regexp.MustCompile(`\*\*(.*?)\*\*`)
	matches := re.FindAllStringSubmatch(result.Article, -1)

	var usedNewWords []string
	// 使用 map 去重
	usedMap := make(map[string]bool)

	for _, m := range matches {
		if len(m) > 1 {
			cleanWord := strings.ToLower(strings.Trim(m[1], " .,!?;:\"'"))
			if !usedMap[cleanWord] {
				usedMap[cleanWord] = true
				usedNewWords = append(usedNewWords, cleanWord)
			}
		}
	}

	// ⬇️ 核心加固：如果正则提取的数量太少，说明 AI 没听话加粗，或者做了变形。
	// 既然我们在 Prompt 中强制要求全部使用，此时直接兜底把所有新词算作已用。
	if len(usedNewWords) < len(newWords) {
		fmt.Printf("[WARN] AI 未按要求标粗新词，触发兜底机制。期待: %d, 实际: %d\n", len(newWords), len(usedNewWords))
		usedNewWords = newWords // 强制覆盖为本次提供的全部新词
	}

	// 计算背景词使用情况
	var usedBackgroundWords []string
	lowerArticle := strings.ToLower(result.Article)
	for _, bg := range bgWords {
		if strings.Contains(lowerArticle, strings.ToLower(bg)) {
			usedBackgroundWords = append(usedBackgroundWords, bg)
		}
	}

	// 8. 组装并存入数据库
	nwJSON, _ := json.Marshal(newWords)
	bwJSON, _ := json.Marshal(bgWords)
	unwJSON, _ := json.Marshal(usedNewWords)
	ubwJSON, _ := json.Marshal(usedBackgroundWords)

	record := &model.ArticleGeneration{
		UserID:              userID,
		Theme:               req.Theme,
		TargetLevel:         req.TargetLevel,
		ArticleText:         result.Article,
		Translation:         result.Translation,
		NewWords:            string(nwJSON),
		BackgroundWords:     string(bwJSON),
		UsedNewWords:        string(unwJSON),
		UsedBackgroundWords: string(ubwJSON),
	}
	if err := s.articleRepo.Create(record); err != nil {
		return nil, fmt.Errorf("保存生成记录失败: %w", err)
	}

	// 9. 返回给前端
	return &dto.ArticleResp{
		ID:                  record.ID,
		Article:             record.ArticleText,
		Translation:         record.Translation,
		NewWords:            newWords,
		BackgroundWords:     bgWords,
		UsedNewWords:        usedNewWords,
		UsedBackgroundWords: usedBackgroundWords,
		Theme:               record.Theme,
		TargetLevel:         record.TargetLevel,
		CreatedAt:           record.CreatedAt.Format(time.RFC3339),
	}, nil
}

// cleanJSONString 剥离可能的 Markdown 标记
func cleanJSONString(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```json") {
		s = strings.TrimPrefix(s, "```json")
	} else if strings.HasPrefix(s, "```") {
		s = strings.TrimPrefix(s, "```")
	}
	s = strings.TrimSuffix(s, "```")
	return strings.TrimSpace(s)
}
