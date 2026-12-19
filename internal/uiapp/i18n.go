package uiapp

const (
	LangEN = "en"
	LangZH = "zh"
)

// Strings holds localized UI text for English and Simplified Chinese.
type Strings struct {
	AppTitle         string
	OpenFolder       string
	OpenFile         string
	FilesTab         string
	OutlineTab       string
	FilterPlaceholder string
	NoFilesTitle     string
	NoFilesHint      string
	NoMatches        string
	NoOutlineTitle   string
	NoOutlineHint    string
	FilesCountFmt    string
	WelcomeTitle     string
	WelcomeHint      string
	ShortcutHint     string
	Loading          string
	LoadFailed       string
	FitPage          string
	FitWidth         string
	ResetZoom        string
	DarkMode         string
	LanguageBtn      string
	PageOfFmt        string
	PageShortFmt     string
	ToastOpenedFmt   string
	ToastFolderFmt   string
	ToastNoPDFs      string
	ToastRestoredFmt string
	ToastErrorTitle  string
	MenuFile         string
	MenuView         string
	MenuNavigate     string
	MenuPrevPage     string
	MenuNextPage     string
	MenuPrevFile     string
	MenuNextFile     string
	MenuZoomIn       string
	MenuZoomOut      string
	MenuToggleSide   string
	MenuToggleFit    string
	MenuDarkMode     string
}

var enStrings = Strings{
	AppTitle:          "PDF Previewer",
	OpenFolder:        "Open Folder",
	OpenFile:          "Open PDF",
	FilesTab:          "Files",
	OutlineTab:        "Outline",
	FilterPlaceholder: "Filter PDFs...",
	NoFilesTitle:      "No PDF files",
	NoFilesHint:       "Choose a folder or open a PDF file",
	NoMatches:         "No matching PDFs",
	NoOutlineTitle:    "No outline",
	NoOutlineHint:     "This document has no table of contents",
	FilesCountFmt:     "%d PDF files",
	WelcomeTitle:      "PDF Previewer",
	WelcomeHint:       "Open a folder or PDF file to start reading",
	ShortcutHint:      "+ / - zoom  ·  Alt+Left / Right switch file  ·  Cmd/Ctrl+O open folder",
	Loading:           "Rendering document...",
	LoadFailed:        "Unable to load PDF",
	FitPage:           "Fit Page",
	FitWidth:          "Fit Width",
	ResetZoom:         "Reset",
	DarkMode:          "Dark",
	LanguageBtn:       "中文",
	PageOfFmt:         "/ %d",
	PageShortFmt:      "p.%d",
	ToastOpenedFmt:    "Opened %s",
	ToastFolderFmt:    "Loaded %d PDFs from %s",
	ToastNoPDFs:       "No PDF files found in the selected folder",
	ToastRestoredFmt:  "Resumed at page %d",
	ToastErrorTitle:   "Error",
	MenuFile:          "File",
	MenuView:          "View",
	MenuNavigate:      "Navigate",
	MenuPrevPage:      "Previous Page",
	MenuNextPage:      "Next Page",
	MenuPrevFile:      "Previous File",
	MenuNextFile:      "Next File",
	MenuZoomIn:        "Zoom In",
	MenuZoomOut:       "Zoom Out",
	MenuToggleSide:    "Toggle Sidebar",
	MenuToggleFit:     "Toggle Fit Mode",
	MenuDarkMode:      "Dark Mode",
}

var zhStrings = Strings{
	AppTitle:          "PDF 预览器",
	OpenFolder:        "打开文件夹",
	OpenFile:          "打开 PDF",
	FilesTab:          "文件列表",
	OutlineTab:        "文档目录",
	FilterPlaceholder: "筛选 PDF 文件...",
	NoFilesTitle:      "暂无 PDF 文件",
	NoFilesHint:       "请选择包含 PDF 的文件夹或单个文件",
	NoMatches:         "没有匹配的 PDF 文件",
	NoOutlineTitle:    "暂无目录",
	NoOutlineHint:     "当前文档不包含书签目录",
	FilesCountFmt:     "共 %d 个 PDF 文件",
	WelcomeTitle:      "PDF 预览器",
	WelcomeHint:       "打开文件夹或 PDF 文件开始阅读",
	ShortcutHint:      "+ / - 缩放  ·  Alt+← / → 切换文件  ·  Cmd/Ctrl+O 打开文件夹",
	Loading:           "正在渲染文档...",
	LoadFailed:        "无法加载 PDF",
	FitPage:           "适应页面",
	FitWidth:          "适应宽度",
	ResetZoom:         "重置",
	DarkMode:          "深色",
	LanguageBtn:       "EN",
	PageOfFmt:         "/ %d",
	PageShortFmt:      "第%d页",
	ToastOpenedFmt:    "已打开 %s",
	ToastFolderFmt:    "从 %s 载入 %d 个 PDF",
	ToastNoPDFs:       "所选文件夹中未找到 PDF 文件",
	ToastRestoredFmt:  "已恢复至第 %d 页",
	ToastErrorTitle:   "加载失败",
	MenuFile:          "文件",
	MenuView:          "视图",
	MenuNavigate:      "导航",
	MenuPrevPage:      "上一页",
	MenuNextPage:      "下一页",
	MenuPrevFile:      "上一个文件",
	MenuNextFile:      "下一个文件",
	MenuZoomIn:        "放大",
	MenuZoomOut:       "缩小",
	MenuToggleSide:    "切换侧边栏",
	MenuToggleFit:     "切换适应模式",
	MenuDarkMode:      "深色模式",
}

// StringsFor returns the localized string table for lang ("zh" or default "en").
func StringsFor(lang string) Strings {
	if lang == LangZH {
		return zhStrings
	}
	return enStrings
}
