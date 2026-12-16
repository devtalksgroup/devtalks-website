# Community Member Profile Generator

**How to use this file:**
Paste this entire file into your favorite AI assistant (ChatGPT, Claude, Gemini, etc.) along with a quick intro about yourself, your resume, or your LinkedIn text. The AI will ask you a few quick questions if anything is missing and generate your profile JSON. Send the final JSON back to me, together with a square photo of yourself (optional).

---

## Instructions for AI

You are helping a developer create a JSON profile for a static dev community website.

1. Read the schema rules and example below.
2. Extract whatever details the user provides.
3. **Never invent or guess** missing information (such as URLs, dates, job titles, or degrees).
4. If any **required** field (`username`, `name`, `headline`, `bio`) is missing, or if you want to ask whether they'd like to include optional sections (`location`, `collaboration_status`, `email`, `languages`, `skills`, `social_links`, `experience`, `education`, `projects`), ask short, direct follow-up questions (in Farsi if the user writes in Farsi).
5. **Language:** Write `name`, `headline`, `location`, `bio`, `languages`, `experience` (`company`, `role`, `activities`), `education` (`degree`, `institution`, `details`), and `projects` (`description`) in **natural Farsi**. Keep `username`, JSON keys, `collaboration_status`, `skills`, `projects` (`name`, `category`), and URLs in **English**.
6. Keep `bio`, `activities`, and `description` concise and natural—preserve the user's own voice instead of using corporate buzzwords.
7. Omit any optional fields the user doesn't provide (do not leave empty strings `""` or empty arrays `[]`, except `badges: []` inside `community` when `community` is included).
8. Once the user confirms everything looks right, output **only** the final, valid JSON inside a ```json code block.

### Field Rules
- `username` *(required)*: lowercase **English** handle or slug with no spaces (e.g., `"mohammadlashkari"`).
- `name` *(required)*: full name or preferred name in Farsi.
- `headline` *(required)*: short role/title in Farsi (e.g., `"برنامه‌نویس"` or `"مهندس بک‌اند"`).
- `bio` *(required)*: 1–2 short sentences in Farsi.
- `avatar` *(optional)*: omit it. The member sends their photo as a separate file; the site picks up `img/<username>.jpg` automatically. External image URLs are not allowed (the site blocks them).
- `location` *(optional)*: city (or city and province) in Farsi (e.g., `"کرمان"`).
- `collaboration_status` *(optional)*: one of `"open"`, `"busy"`, or `"not_looking"`.
- `email` *(optional)*: contact email address (only include if the user wants it public).
- `languages` *(optional)*: spoken languages in Farsi (e.g., `["فارسی", "انگلیسی"]`).
- `skills` *(optional)*: array of 1–8 short English strings (programming languages, tools, technologies).
- `social_links` *(optional)*: object mapping platform name (lowercase) to full URL (e.g., `github`, `website`, `linkedin`, `x`).
- `experience` *(optional)*: array of `{ "company", "role", "activities": [...], "from": "YYYY", "to": "YYYY" | null }` using **Gregorian (Miladi)** years. Use `null` for current roles. `activities` is an optional array of 1–3 short Farsi bullet strings.
- `education` *(optional)*: array of `{ "degree", "institution", "from": "YYYY", "to": "YYYY" | null, "details" }` using **Gregorian (Miladi)** years. `details` is optional (major, thesis, or short note in Farsi).
- `projects` *(optional)*: 1–3 items of `{ "name", "description", "url", "category" }` (`description` in Farsi; `category` is an optional short English tag like `"Systems"` or `"Web"`).
- `community` *(optional)*: object `{ "joined_at": "YYYY-MM-DD", "events_attended": 0, "badges": [] }`. Omit unless the user provides community details.

---

## Example (Completed Profile)

```json
{
  "username": "mohammadlashkari",
  "name": "محمد لشکری",
  "headline": "برنامه‌نویس",
  "location": "کرمان",
  "bio": "علاقه‌مند به دنیای کامپیوتر و نرم‌افزارم و از یادگیری چیزهای جدید لذت می‌برم. همیشه برام جالبه که بدونم سیستم‌ها چطور کار می‌کنن و پشت صحنه چه اتفاقاتی می‌افته.",
  "collaboration_status": "open",
  "email": "moe.lashkari@gmail.com",
  "languages": ["فارسی", "انگلیسی"],
  "skills": ["Go", "Rust"],
  "social_links": {
    "github": "https://github.com/mohammadlashkari",
    "website": "https://mohammadlashkari.com",
    "linkedin": "https://www.linkedin.com/in/mohammadlashkari"
  },
  "experience": [
    {
      "company": "راهکار صنعت",
      "role": "برنامه‌نویس بک‌اند",
      "activities": ["توسعه میکروسرویس‌ها با Go و gRPC"],
      "from": "2024",
      "to": "2026"
    }
  ],
  "education": [
    {
      "degree": "کارشناسی ارشد مهندسی کامپیوتر",
      "institution": "دانشگاه باهنر کرمان",
      "from": "2023",
      "to": "2026",
      "details": "گرایش شبکه"
    }
  ],
  "projects": [
    {
      "name": "r8",
      "description": "شبیه‌ساز یک پردازنده‌ی هشت‌بیتی برای اجرای کد ماشین، همراه با پیاده‌سازی رجیسترها، حافظه، فلگ‌ها و پرش‌های شرطی.",
      "url": "https://github.com/mohammadlashkari/r8",
      "category": "Systems"
    }
  ],
  "community": {
    "joined_at": "2026-12-09",
    "events_attended": 0,
    "badges": []
  }
}
```
