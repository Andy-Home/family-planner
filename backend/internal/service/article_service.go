package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"family-planner/backend/internal/client/deepseek"
	"family-planner/backend/internal/dto"
	"family-planner/backend/internal/model"
	"family-planner/backend/internal/repository"
)

type ArticleService struct {
	wordRepo       *repository.VocabWordRepo
	articleRepo    *repository.ArticleRepo // 需新建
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

// Generate 生成短文
func (s *ArticleService) Generate(ctx context.Context, userID uint, req dto.GenerateArticleReq) (*dto.ArticleResp, error) {
	// 1. 查词汇
	newWordsData, err := s.wordRepo.FindTodayNewWords(userID)
	if err != nil {
		return nil, err
	}
	if len(newWordsData) == 0 {
		return nil, errors.New("今日无新词，请先同步今日词汇")
	}

	bgWordsData, _ := s.wordRepo.FindRecentBackgroundWords(userID, 20)

	var newWords []string
	for _, w := range newWordsData {
		newWords = append(newWords, w.Spelling)
	}
	var bgWords []string
	for _, w := range bgWordsData {
		bgWords = append(bgWords, w.Spelling)
	}

	// 2. 组装 Prompt (严格使用你的模板)
	systemPrompt := "You are an English learning content creator and tutor."
	userPrompt := fmt.Sprintf(`
Generate a coherent English short passage based on the provided vocabulary.

# Input Data
- New Words (MUST USE): %v
- Background Words (Reference Only): %v
- Target Level: %s
- Theme: %s

# Constraints
1. You MUST use EVERY word in the "New Words" list. Bold them in the article, e.g. **word**. Do not replace them with synonyms.
2. You MAY use the "Background Words" to control difficulty and make the passage natural. You are NOT required to use all of them. Prioritize natural flow over word coverage.
3. The language should match %s. Use clear sentences. Avoid overly complex clauses.
4. Length: 150-250 words.

# Output Format
Return ONLY a valid JSON object. Do not include any extra text outside the JSON.
{
  "article": "English passage with **new words** bolded.",
  "translation": "Chinese translation of the article.",
  "new_words_used": ["word1", "word2"],
  "background_words_used": ["wordA", "wordB"]
}
`, newWords, bgWords, req.TargetLevel, req.Theme, req.TargetLevel)

	// 3. 调 DeepSeek
	rawJSON, err := s.deepseekClient.GenerateJSON(ctx, s.deepseekModel, systemPrompt, userPrompt)
	if err != nil {
		return nil, fmt.Errorf("AI 服务暂时不可用: %w", err)
	}

	// 4. 清理 Markdown 代码块标记
	cleanJSON := cleanJSONString(rawJSON)

	var result struct {
		Article             string   `json:"article"`
		Translation         string   `json:"translation"`
		NewWordsUsed        []string `json:"new_words_used"`
		BackgroundWordsUsed []string `json:"background_words_used"`
	}
	if err := json.Unmarshal([]byte(cleanJSON), &result); err != nil {
		return nil, errors.New("AI 返回格式异常，请重新生成")
	}

	if result.Article == "" {
		return nil, errors.New("AI 生成短文为空，请重新生成")
	}

	// 5. 兜底逻辑
	if len(result.NewWordsUsed) == 0 {
		result.NewWordsUsed = newWords
	}

	// 6. 存入数据库
	nwJSON, _ := json.Marshal(newWords)
	bwJSON, _ := json.Marshal(bgWords)
	unwJSON, _ := json.Marshal(result.NewWordsUsed)
	ubwJSON, _ := json.Marshal(result.BackgroundWordsUsed)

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

	// 7. 返回
	return &dto.ArticleResp{
		ID:                  record.ID,
		Article:             record.ArticleText,
		Translation:         record.Translation,
		NewWords:            newWords,
		BackgroundWords:     bgWords,
		UsedNewWords:        result.NewWordsUsed,
		UsedBackgroundWords: result.BackgroundWordsUsed,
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
		if before, ok := strings.CutSuffix(s, "```"); ok {
			s = before
		}
	} else if strings.HasPrefix(s, "```") {
		s = strings.TrimPrefix(s, "```")
		if before, ok := strings.CutSuffix(s, "```"); ok {
			s = before
		}
	}
	return strings.TrimSpace(s)
}
