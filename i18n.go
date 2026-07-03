package main

import (
	"html/template"
	"net/http"
)

const langCookieName = "bekmei_lang"
const defaultLang = "ru"

func langFromRequest(r *http.Request) string {
	if c, err := r.Cookie(langCookieName); err == nil && (c.Value == "en" || c.Value == "ru") {
		return c.Value
	}
	return defaultLang
}

func otherLang(lang string) string {
	if lang == "ru" {
		return "en"
	}
	return "ru"
}

func T(lang, key string) string {
	if m, ok := translations[lang]; ok {
		if v, ok := m[key]; ok {
			return v
		}
	}
	if v, ok := translations[defaultLang][key]; ok {
		return v
	}
	return key
}

var i18nFuncMap = template.FuncMap{
	"T": T,
}

func (a *App) handleLangSwitch(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	if code != "en" && code != "ru" {
		a.renderNotFound(w, r)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     langCookieName,
		Value:    code,
		Path:     "/",
		MaxAge:   60 * 60 * 24 * 365,
		SameSite: http.SameSiteLaxMode,
	})
	back := r.Header.Get("Referer")
	if back == "" {
		back = "/"
	}
	http.Redirect(w, r, back, http.StatusSeeOther)
}

var translations = map[string]map[string]string{
	"ru": {
		"nav_workspace":    "Рабочее пространство",
		"nav_dashboard":    "Дашборд",
		"nav_students":     "Сотрудники",
		"nav_courses":      "Курсы",
		"nav_certificates": "Сертификаты",
		"nav_export_csv":   "Экспорт в CSV",
		"nav_theme":        "Тема",
		"topbar_students":  "Всего сотрудников",
		"topbar_certs":     "Всего сертификатов",
		"topbar_expiring":  "Истекают скоро",
		"avatar_name":      "BekMei Center",
		"avatar_subtitle":  "Астана, Казахстан",

		"greeting_morning":   "Доброе утро",
		"greeting_afternoon": "Добрый день",
		"greeting_evening":   "Добрый вечер",

		"dashboard_welcome":      "С возвращением, BekMei",
		"dashboard_subtitle":     "%d сотрудников зачислено на %d программ обучения.",
		"dashboard_cert_health":  "%d действительны &middot; %d истекают &middot; %d просрочены",
		"hero_issue_cert":        "+ Выдать сертификат",
		"hero_add_student":       "+ Добавить сотрудника",
		"ring_valid":             "действ.",
		"dashboard_this_month":   "В этом месяце",
		"dashboard_certs_issued": "Выдано сертификатов",
		"dashboard_this_week":    "За эту неделю",
		"dashboard_new_students": "Новых сотрудников",
		"dashboard_last_issued":  "Последний выдан",
		"dashboard_today":        "Сегодня",
		"dashboard_days_ago":     "%d дн. назад",
		"dashboard_no_data":      "—",
		"dashboard_training_hrs": "Часов обучения",
		"needs_attention":        "Требует внимания",
		"all_good_expiring":      "Нет истекающих сертификатов — всё в порядке.",
		"overview":               "Обзор",
		"all_certificates_link":  "Все сертификаты &rarr;",
		"bento_students":         "Сотрудники",
		"bento_total_registered": "всего зарегистрировано",
		"bento_added_this_month": "%d добавлено в этом месяце",
		"bento_training_hours":   "Часы обучения",
		"bento_delivered_total":  "проведено всего",
		"bento_courses":          "Курсы",
		"bento_active_programs":  "активных программ",
		"bento_expiring_soon":    "Истекают скоро",
		"bento_within_60_days":   "в течение 60 дней",
		"bento_cert_rate":        "Доля действующих",
		"bento_currently_valid":  "сертификатов действительны",

		"th_name":        "Имя",
		"th_position":    "Должность",
		"th_company":     "Подразделение",
		"th_phone":       "Телефон",
		"th_email":       "Email",
		"th_joined":      "Добавлен",
		"th_title":       "Название",
		"th_duration":    "Периодичность",
		"th_description": "Описание",
		"th_number":      "Номер",
		"th_student":     "Сотрудник",
		"th_course":      "Курс",
		"th_issued":      "Выдан",
		"th_expires":     "Истекает",
		"th_status":      "Статус",

		"students_title":        "Сотрудники",
		"students_subtitle":     "%d зарегистрировано всего.",
		"students_add":          "+ Добавить сотрудника",
		"search_placeholder_st": "Поиск по имени, подразделению, телефону…",
		"search_btn":            "Поиск",
		"clear":                 "Сбросить",
		"students_empty_query":  "Никто не найден по запросу «%s».",
		"students_empty_none":   "Пока нет сотрудников — добавьте первого.",
		"not_provided":          "Не указано",
		"dash":                  "—",

		"btn_edit":   "Изменить",
		"btn_delete": "Удалить",
		"btn_save":   "Сохранить",
		"btn_cancel": "Отмена",
		"btn_view":   "Открыть",
		"btn_print":  "Печать",

		"confirm_delete_student": "Удалить этого сотрудника и все его сертификаты?",
		"confirm_delete_course":  "Удалить этот курс?",
		"confirm_delete_cert":    "Удалить этот сертификат?",

		"student_form_add_title":  "Новый сотрудник",
		"student_form_edit_title": "Изменить сотрудника",
		"field_full_name":         "ФИО *",
		"field_company":           "Подразделение",
		"field_position":          "Должность",

		"student_view_since":   "Сотрудник с %s",
		"contact_details":      "Контактные данные",
		"certificates_section": "Сертификаты",
		"no_certs_for_student": "У этого сотрудника пока нет сертификатов.",

		"courses_title":    "Курсы",
		"courses_subtitle": "Программы обучения, которые проводит центр.",
		"courses_add":      "+ Добавить курс",
		"courses_empty":    "Пока нет курсов — добавьте первый.",

		"course_form_add_title":  "Новый курс",
		"course_form_edit_title": "Изменить курс",
		"field_title":            "Название *",
		"field_duration":         "Периодичность",
		"field_description":      "Описание",

		"certs_title":          "Сертификаты",
		"certs_subtitle":       "%d выдано всего.",
		"certs_export":         "Экспорт CSV",
		"certs_issue":          "+ Выдать сертификат",
		"search_placeholder_c": "Поиск по номеру, сотруднику, курсу…",
		"certs_empty_query":    "Ничего не найдено по запросу «%s».",
		"certs_empty_none":     "Сертификаты ещё не выданы.",

		"cert_form_title":        "Выдать сертификат",
		"field_student":          "Сотрудник *",
		"field_course":           "Курс *",
		"field_issue_date":       "Дата выдачи *",
		"field_valid_years":      "Срок действия (лет)",
		"field_valid_years_hint": "Дата истечения рассчитывается автоматически.",
		"select_student":         "Выберите сотрудника…",
		"select_course":          "Выберите курс…",
		"cert_form_need_student": "Сначала добавьте хотя бы одного сотрудника.",
		"issue_button":           "Выдать сертификат",

		"cert_view_issued_to":       "Выдан сотруднику %s",
		"certificate_of_completion": "Сертификат об обучении",
		"this_certifies_that":       "Настоящим подтверждается, что",
		"has_completed":             "успешно прошёл(а) курс",
		"certificate_no":            "Сертификат № %s",

		"status_valid":   "Действителен",
		"status_warning": "Истекает скоро",
		"status_expired": "Просрочен",
		"status_unknown": "Неизвестно",

		"404_title":         "404",
		"404_text":          "Страница, которую вы ищете, не существует.",
		"back_to_dashboard": "Вернуться на дашборд",

		"footer_text": "BekMei Training Center &middot; Система учёта сотрудников и сертификатов",

		"flash_student_added":   "Сотрудник добавлен.",
		"flash_student_updated": "Данные сотрудника обновлены.",
		"flash_student_removed": "Сотрудник удалён.",
		"flash_course_added":    "Курс добавлен.",
		"flash_course_updated":  "Курс обновлён.",
		"flash_course_removed":  "Курс удалён.",
		"flash_course_in_use":   "Нельзя удалить курс, по которому уже выданы сертификаты.",
		"flash_cert_issued":     "Сертификат выдан.",
		"flash_cert_removed":    "Сертификат удалён.",

		"err_full_name_required":    "Укажите ФИО.",
		"err_email_invalid":         "Похоже, email указан некорректно.",
		"err_course_title_required": "Укажите название курса.",
		"err_invalid_student":       "Выберите сотрудника из списка.",
		"err_invalid_course":        "Выберите курс из списка.",
		"err_invalid_date":          "Дата выдачи указана некорректно.",
		"err_save_student":          "Не удалось сохранить данные сотрудника.",
		"err_save_course":           "Не удалось сохранить курс.",
		"err_issue_cert":            "Не удалось выдать сертификат.",
	},
	"en": {
		"nav_workspace":    "Workspace",
		"nav_dashboard":    "Dashboard",
		"nav_students":     "Employees",
		"nav_courses":      "Courses",
		"nav_certificates": "Certificates",
		"nav_export_csv":   "Export CSV",
		"nav_theme":        "Theme",
		"topbar_students":  "Total employees",
		"topbar_certs":     "Total certificates",
		"topbar_expiring":  "Expiring soon",
		"avatar_name":      "BekMei Center",
		"avatar_subtitle":  "Astana, Kazakhstan",

		"greeting_morning":   "Good morning",
		"greeting_afternoon": "Good afternoon",
		"greeting_evening":   "Good evening",

		"dashboard_welcome":      "Welcome back, BekMei",
		"dashboard_subtitle":     "%d employees enrolled across %d training programs.",
		"dashboard_cert_health":  "%d valid &middot; %d expiring &middot; %d expired",
		"hero_issue_cert":        "+ Issue Certificate",
		"hero_add_student":       "+ Add Employee",
		"ring_valid":             "valid",
		"dashboard_this_month":   "This month",
		"dashboard_certs_issued": "Certificates issued",
		"dashboard_this_week":    "This week",
		"dashboard_new_students": "New employees",
		"dashboard_last_issued":  "Last issued",
		"dashboard_today":        "Today",
		"dashboard_days_ago":     "%dd ago",
		"dashboard_no_data":      "—",
		"dashboard_training_hrs": "Training hours",
		"needs_attention":        "Needs attention",
		"all_good_expiring":      "Nothing expiring soon — all certificates are in good standing.",
		"overview":               "Overview",
		"all_certificates_link":  "All certificates &rarr;",
		"bento_students":         "Employees",
		"bento_total_registered": "total registered",
		"bento_added_this_month": "%d added this month",
		"bento_training_hours":   "Training hours",
		"bento_delivered_total":  "delivered in total",
		"bento_courses":          "Courses",
		"bento_active_programs":  "active programs",
		"bento_expiring_soon":    "Expiring soon",
		"bento_within_60_days":   "within 60 days",
		"bento_cert_rate":        "Certificate rate",
		"bento_currently_valid":  "currently valid",

		"th_name":        "Name",
		"th_position":    "Position",
		"th_company":     "Department",
		"th_phone":       "Phone",
		"th_email":       "Email",
		"th_joined":      "Joined",
		"th_title":       "Title",
		"th_duration":    "Cycle",
		"th_description": "Description",
		"th_number":      "Number",
		"th_student":     "Employee",
		"th_course":      "Course",
		"th_issued":      "Issued",
		"th_expires":     "Expires",
		"th_status":      "Status",

		"students_title":        "Employees",
		"students_subtitle":     "%d registered in total.",
		"students_add":          "+ Add Employee",
		"search_placeholder_st": "Search by name, department, phone…",
		"search_btn":            "Search",
		"clear":                 "Clear",
		"students_empty_query":  "No employees match \"%s\".",
		"students_empty_none":   "No employees yet — add the first one.",
		"not_provided":          "Not provided",
		"dash":                  "—",

		"btn_edit":   "Edit",
		"btn_delete": "Delete",
		"btn_save":   "Save",
		"btn_cancel": "Cancel",
		"btn_view":   "View",
		"btn_print":  "Print",

		"confirm_delete_student": "Delete this employee and all their certificates?",
		"confirm_delete_course":  "Delete this course?",
		"confirm_delete_cert":    "Delete this certificate?",

		"student_form_add_title":  "Add New Employee",
		"student_form_edit_title": "Edit Employee",
		"field_full_name":         "Full name *",
		"field_company":           "Department",
		"field_position":          "Position",

		"student_view_since":   "Employee since %s",
		"contact_details":      "Contact details",
		"certificates_section": "Certificates",
		"no_certs_for_student": "No certificates issued to this employee yet.",

		"courses_title":    "Courses",
		"courses_subtitle": "Training programs offered by the center.",
		"courses_add":      "+ Add Course",
		"courses_empty":    "No courses yet — add the first one.",

		"course_form_add_title":  "Add New Course",
		"course_form_edit_title": "Edit Course",
		"field_title":            "Title *",
		"field_duration":         "Cycle",
		"field_description":      "Description",

		"certs_title":          "Certificates",
		"certs_subtitle":       "%d issued in total.",
		"certs_export":         "Export CSV",
		"certs_issue":          "+ Issue Certificate",
		"search_placeholder_c": "Search by number, employee, course…",
		"certs_empty_query":    "No certificates match \"%s\".",
		"certs_empty_none":     "No certificates issued yet.",

		"cert_form_title":        "Issue Certificate",
		"field_student":          "Employee *",
		"field_course":           "Course *",
		"field_issue_date":       "Issue date *",
		"field_valid_years":      "Valid for (years)",
		"field_valid_years_hint": "Expiry date is calculated automatically.",
		"select_student":         "Select an employee…",
		"select_course":          "Select a course…",
		"cert_form_need_student": "Add at least one employee before issuing a certificate.",
		"issue_button":           "Issue Certificate",

		"cert_view_issued_to":       "Issued to %s",
		"certificate_of_completion": "Certificate of Completion",
		"this_certifies_that":       "This certifies that",
		"has_completed":             "has successfully completed the course",
		"certificate_no":            "Certificate No. %s",

		"status_valid":   "Valid",
		"status_warning": "Expiring soon",
		"status_expired": "Expired",
		"status_unknown": "Unknown",

		"404_title":         "404",
		"404_text":          "The page you're looking for doesn't exist.",
		"back_to_dashboard": "Back to Dashboard",

		"footer_text": "BekMei Training Center &middot; Employee &amp; Certificate Management System",

		"flash_student_added":   "Employee added.",
		"flash_student_updated": "Employee updated.",
		"flash_student_removed": "Employee removed.",
		"flash_course_added":    "Course added.",
		"flash_course_updated":  "Course updated.",
		"flash_course_removed":  "Course removed.",
		"flash_course_in_use":   "Can't delete a course that has certificates issued against it.",
		"flash_cert_issued":     "Certificate issued.",
		"flash_cert_removed":    "Certificate removed.",

		"err_full_name_required":    "Full name is required.",
		"err_email_invalid":         "Email address looks invalid.",
		"err_course_title_required": "Course title is required.",
		"err_invalid_student":       "Please choose a valid employee.",
		"err_invalid_course":        "Please choose a valid course.",
		"err_invalid_date":          "Issue date must be a valid date.",
		"err_save_student":          "Could not save employee.",
		"err_save_course":           "Could not save course.",
		"err_issue_cert":            "Could not issue certificate.",
	},
}
