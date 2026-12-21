package agent

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type LLM interface {
	Generate(ctx context.Context, prompt string) (string, error)
}

type DocumentSaver interface {
	SaveMarkdown(
		ctx context.Context,
		filename string,
		content string,
	) error
}

type Nodes struct {
	llm   LLM
	saver DocumentSaver
}

func NewNode(model LLM) *Nodes {
	return &Nodes{
		llm: model,
	}
}

func (n *Nodes) GenerateTitle(
	ctx context.Context,
	state *ResearchState,
) error {
	prompt := fmt.Sprintf(`
برای موضوع زیر یک عنوان علمی، دقیق و دانشگاهی به زبان فارسی پیشنهاد بده.

موضوع: %s

فقط عنوان را بنویس. هیچ توضیح اضافه‌ای نده.
`, state.Topic)

	title, err := n.llm.Generate(ctx, prompt)

	if err != nil {
		return fmt.Errorf("generate title: %w", err)
	}

	state.Title = strings.TrimSpace(title)

	return nil
}

func (n *Nodes) GenerateOutline(
	ctx context.Context,
	state *ResearchState,
) error {
	prompt := fmt.Sprintf(`
برای مقاله علمی زیر یک ساختار دانشگاهی به زبان فارسی طراحی کن.

عنوان: %s
موضوع: %s

بین 5 تا 7 سرفصل پیشنهاد بده.

هر سرفصل را در یک خط بنویس.
از شماره‌گذاری استفاده کن.
هیچ توضیح اضافه‌ای ننویس.
`, state.Title, state.Topic)

	outline, err := n.llm.Generate(ctx, prompt)

	if err != nil {
		return fmt.Errorf("generate outline: %w", err)
	}

	lines := strings.Split(outline, "\n")
	state.Outline = make([]string, 0, len(lines))

	for _, line := range lines {
		line = strings.TrimSpace(line)

		if line != "" {
			state.Outline = append(state.Outline, line)
		}
	}

	if len(state.Outline) == 0 {
		return fmt.Errorf("generated outline is empty")
	}

	return nil
}

func (n *Nodes) GeneratePaper(
	ctx context.Context,
	state *ResearchState,
) error {
	outline := strings.Join(state.Outline, "\n")

	prompt := fmt.Sprintf(`
یک مقاله علمی و دانشگاهی به زبان فارسی بنویس.

عنوان:
%s

موضوع:
%s

ساختار مقاله:
%s

دستورالعمل:
- از زبان رسمی و علمی استفاده کن.
- مقاله دارای مقدمه، بدنه اصلی و نتیجه‌گیری باشد.
- سرفصل‌های داده‌شده را رعایت کن.
- بین بخش‌ها ارتباط منطقی برقرار کن.
- از ادعاهای علمی ساختگی و آمار بدون منبع خودداری کن.
- منابع، DOI یا ارجاعات جعلی تولید نکن.
- اگر منبع معتبری در اختیار نداری، بخش منابع را با عبارت «نیازمند تکمیل منابع معتبر» مشخص کن.
- خروجی را با Markdown بنویس.
`, state.Title, state.Topic, outline)

	content, err := n.llm.Generate(ctx, prompt)

	if err != nil {
		return fmt.Errorf("generate paper: %w", err)
	}

	state.Content = strings.TrimSpace(content)

	if state.Content == "" {
		return fmt.Errorf("generated paper is empty")
	}

	return nil
}

func (n *Nodes) ReviewPaper(
	ctx context.Context,
	state *ResearchState,
) error {
	prompt := fmt.Sprintf(`
مقاله زیر را از نظر کیفیت علمی و نگارشی بررسی کن.

عنوان:
%s

متن مقاله:
%s

موارد بررسی:
1. انسجام ساختار
2. ارتباط محتوا با موضوع
3. کیفیت زبان فارسی
4. تکرار مطالب
5. ادعاهای بدون منبع

در پایان، نقاط ضعف و پیشنهادهای اصلاحی را به زبان فارسی بنویس.

مقاله را دوباره تولید نکن.
`, state.Title, state.Content)

	review, err := n.llm.Generate(ctx, prompt)

	if err != nil {
		return fmt.Errorf("review paper: %w", err)
	}

	state.Review = strings.TrimSpace(review)

	return nil
}

func (n *Nodes) SetDocumentSaver(saver DocumentSaver) {
	n.saver = saver
}

func (n *Nodes) SavePaper(
	ctx context.Context,
	state *ResearchState,
) error {
	if n.saver == nil {
		return fmt.Errorf("document saver is not configured")
	}

	if strings.TrimSpace(state.Content) == "" {
		return fmt.Errorf("paper content is empty")
	}

	filename := fmt.Sprintf(
		"persian-research-%d.md",
		time.Now().Unix(),
	)

	content := fmt.Sprintf(`# %s

%s

---

## ارزیابی مقاله

%s
`,
		state.Title,
		state.Content,
		state.Review,
	)

	if err := n.saver.SaveMarkdown(
		ctx,
		filename,
		content,
	); err != nil {
		return fmt.Errorf("save paper through MCP: %w", err)
	}

	state.OuputPath = "05-Persian-Research-Agent/documents/" + filename

	return nil
}
