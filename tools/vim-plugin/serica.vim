" Serica 语言 Vim 插件（语法高亮 + 文件类型）
" 安装：cp -r 到 ~/.vim/pack/plugins/start/serica/
if exists("g:loaded_serica")
  finish
endif
let g:loaded_serica = 1

if !exists("g:serica_no_syntax")
  syntax clear
  syntax case match
  syntax match sericaComment "（.*）"
  syntax match sericaModule "《[^》]*》"
  syntax keyword sericaKeyword 设定 规则 输出 导入 常数 记录 枚举 联合 输入 导出 锁 线程 通道 函数 通用 例
  syntax match sericaKeyword "段结束。"
  syntax keyword sericaBuiltin 读文件 写文件 读流 写流 打开连接 发送文本 接收文本 关闭连接
  syntax keyword sericaBuiltin 读取环境 启动程序 等待程序 取时间 取日期
  syntax region sericaString start="「" end="」"
  syntax match sericaNumber "\d\+"
  syntax match sericaIdentifier "[一-鿿]\+"
  highlight def link sericaComment Comment
  highlight def link sericaModule Special
  highlight def link sericaKeyword Keyword
  highlight def link sericaBuiltin Type
  highlight def link sericaString String
  highlight def link sericaNumber Number
  highlight def link sericaIdentifier Identifier
endif

if !exists("g:serica_no_filetype")
  filetype add serica *.serica
  autocmd BufRead,BufNewFile *.serica set filetype=serica
endif

setlocal noexpandtab shiftwidth=0 tabstop=0
setlocal matchpairs+=「」,〈〉,《》,【】
