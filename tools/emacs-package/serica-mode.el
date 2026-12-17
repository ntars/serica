;;; serica-mode.el --- Serica 语言 Emacs major mode
;;; Commentary:
;; 安装：将本文件加入 load-path，然后 M-x serica-mode
;; 或加入 .emacs.d/init.el:
;;   (add-to-list 'load-path "~/.emacs.d/serica/")
;;   (require 'serica-mode)
;;; Code:

(require 'cl-lib)

(defconst serica-mode-map
  (let ((map (make-sparse-keymap)))
    map))

(defconst serica-mode-syntax-table
  (let ((table (make-syntax-table)))
    (setq table)
    table))

(defconst serica-font-lock-keywords
  (list
   ;; 注释
   (list "（[^）]*）" 1 font-lock-comment-face)
   ;; 篇名
   (list "《[^》]*》" 0 font-lock-constant-face)
   ;; 关键字
   (list "\\(设定\\|规则\\|输出\\|导入\\|常数\\|记录\\|枚举\\|联合\\|输入\\|导出\\|锁\\|线程\\|通道\\|函数\\|通用\\|例\\)"
         1 font-lock-keyword-face)
   (list "段结束。" 0 font-lock-keyword-face)
   ;; 内置名
   (list "\\(读文件\\|写文件\\|读流\\|写流\\|打开连接\\|发送文本\\|接收文本\\|关闭连接\\|读取环境\\|启动程序\\|等待程序\\)"
         1 font-lock-type-face)
   ;; 字符串
   (list "「[^」]*」" 0 font-lock-string-face)
   ;; 数字
   (list "[0-9]+" 0 font-lock-constant-face)
   ;; 汉字标识符
   (list "[\u4e00-\u9fff]+" 0 font-lock-function-name-face)))

(define-derived-mode serica-mode fundamental-mode "Serica"
  "Major mode for Serica language."
  (set-syntax-table serica-mode-syntax-table)
  (set (make-local-variable 'font-lock-defaults) '(serica-font-lock-keywords))
  (setq indent-tabs-mode nil)
  (setq tab-width 0))

(define-derived-mode 'serica-mode 'fundamental-mode "Serica"
  "Major mode for the Serica programming language.

Serica is a Chinese-first programming language with:
- Full-width punctuation as delimiters
- Zero-indentation (no spaces/tabs for structure)
- All Chinese keywords and identifiers
- 16 sentence forms

\\{serica-mode-map}")

(add-to-list 'auto-mode-alist '("\\.serica\\'" . serica-mode))
(provide 'serica-mode)
;;; serica-mode.el ends here
