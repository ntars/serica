package sir

import "fmt"

// 拼音表：`.serica` 的中文名在 `.sir` 里要变成 ASCII 名（手册 §2.3）。
// 表里是常用字，未收录的字退化为 `u<码点十六进制>`（确定性、纯 ASCII）。
// 全量拼音表是人工定稿项（见 TODO）。
var 拼音表 = map[rune]string{
	'甲': "jia", '乙': "yi", '丙': "bing", '丁': "ding", '戊': "wu", '己': "ji",
	'庚': "geng", '辛': "xin", '壬': "ren", '癸': "gui", '子': "zi", '丑': "chou",
	'寅': "yin", '卯': "mao", '辰': "chen", '巳': "si", '加': "jia", '法': "fa",
	'和': "he", '差': "cha", '积': "ji", '商': "shang", '奇': "qi", '偶': "ou",
	'数': "shu", '字': "zi", '结': "jie", '论': "lun", '学': "xue", '生': "sheng",
	'成': "cheng", '绩': "ji", '记': "ji", '录': "lu", '姓': "xing", '名': "ming",
	'分': "fen", '档': "dang", '次': "ci", '取': "qu", '大': "da", '前': "qian",
	'后': "hou", '最': "zui", '高': "gao", '并': "bing", '发': "fa", '计': "ji",
	'令': "ling", '牌': "pai", '一': "yi", '二': "er", '三': "san", '四': "si",
	'五': "wu", '六': "liu", '七': "qi", '八': "ba", '九': "jiu", '十': "shi",
	'累': "lei", '序': "xu", '号': "hao", '找': "zhao", '位': "wei", '置': "zhi",
	'外': "wai", '文': "wen", '本': "ben", '原': "yuan", '理': "li", '处': "chu", '斐': "fei",
	'波': "bo", '那': "na", '契': "qi", '栈': "zhan", '元': "yuan", '素': "su",
	'入': "ru", '出': "chu", '顶': "ding", '层': "ceng", '主': "zhu", '调': "diao",
	'用': "yong", '返': "fan", '回': "hui", '值': "zhi", '变': "bian", '量': "liang",
	'循': "xun", '环': "huan", '只': "zhi", '要': "yao", '停': "ting", '止': "zhi",
	'如': "ru", '果': "guo", '否': "fou", '则': "ze", '匹': "pi", '配': "pei",
	'情': "qing", '形': "xing", '其': "qi", '他': "ta", '尝': "chang", '试': "shi",
	'收': "shou", '尾': "wei", '抛': "pao", '段': "duan", '函': "han", '通': "tong",
	'类': "lei", '型': "xing", '别': "bie", '枚': "mei", '举': "ju", '联': "lian",
	'合': "he", '导': "dao", '常': "chang", '设': "she", '定': "ding", '输': "shu",
	'例': "li", '锁': "suo", '线': "xian", '程': "cheng", '道': "dao", '系': "xi",
	'统': "tong", '汇': "hui", '编': "bian", '空': "kong", '真': "zhen", '假': "jia",
	'指': "zhi", '针': "zhen", '列': "lie", '表': "biao", '组': "zu", '长': "chang",
	'可': "ke", '选': "xuan", '弱': "ruo", '引': "yin", '易': "yi", '符': "fu",
	'转': "zhuan", '换': "huan", '截': "jie", '连': "lian", '接': "jie", '追': "zhui",
	'删': "shan", '除': "chu", '插': "cha", '项': "xiang", '地': "di", '址': "zhi",
	'执': "zhi", '行': "xing", '等': "deng", '待': "dai", '知': "zhi", '申': "shen",
	'请': "qing", '内': "nei", '存': "cun", '释': "shi", '放': "fang", '复': "fu",
	'制': "zhi", '比': "bi", '较': "jiao", '对': "dui", '齐': "qi", '屏': "ping",
	'障': "zhang", '中': "zhong", '断': "duan", '端': "duan", '口': "kou", '读': "du",
	'写': "xie",
	'温': "wen", '度': "du", '华': "hua", '摄': "she", '氏': "shi", '容': "rong",
	'器': "qi", '首': "shou", '平': "ping", '均': "jun", '总': "zong", '排': "pai",
	'顺': "shun", '逆': "ni", '交': "jiao", '替': "ti", '半': "ban", '径': "jing",
	'面': "mian", '周': "zhou", '速': "su", '率': "lv", '距': "ju",
	'离': "li", '时': "shi", '间': "jian", '年': "nian", '月': "yue", '日': "ri",
	'秒': "miao", '刻': "ke", '重': "zhong", '轻': "qing", '队': "dui",
	'树': "shu", '图': "tu", '节': "jie", '点': "dian", '边': "bian", '路': "lu",
	'搜': "sou", '索': "suo", '查': "cha", '询': "xun",
	'评': "ping", '级': "ji", '据': "ju", '集': "ji",
	'求': "qiu", '解': "jie", '方': "fang", '根': "gen",
	'立': "li", '体': "ti", '球': "qiu", '圆': "yuan",
	'为': "wei", '整': "zheng", '于': "yu", '千': "qian", '万': "wan",
	'百': "bai", '亿': "yi", '上': "shang", '标': "biao", '且': "qie",
	'未': "wei", '束': "shu", '午': "wu", '酉': "you", '戌': "xu",
	'亥': "hai", '产': "chan", '步': "bu", '的': "de", '在': "zai",
	'单': "dan", '规': "gui", '过': "guo", '跳': "tiao", '双': "shuang",
	'串': "chuan", '词': "ci", '参': "can", '小': "xiao", '池': "chi",
	'余': "yu", '第': "di", '是': "shi", '码': "ma", '起': "qi",
	'错': "cuo", '寻': "xun", '注': "zhu", '以': "yi", '展': "zhan",
	'不': "bu", '乘': "cheng", '宽': "kuan", '反': "fan", '句': "ju",
	'左': "zuo", '册': "ce", '套': "tao", '右': "you", '开': "kai",
	'建': "jian", '减': "jian", '或': "huo", '条': "tiao", '流': "liu",
	'去': "qu", '个': "ge", '得': "de", '件': "jian", '者': "zhe",
	'槽': "cao", '画': "hua", '测': "ce", '当': "dang", '目': "mu",
	'语': "yu", '续': "xu", '特': "te", '零': "ling", '化': "hua",
	'式': "shi", '绝': "jue", '性': "xing", '有': "you", '横': "heng",
	'纵': "zong", '无': "wu", '账': "zhang", '模': "mo", '动': "dong",
	'块': "u5757", '按': "u6309", '预': "u9884", '坐': "u5750", '缀': "u7f00",
	'操': "u64cd", '判': "u5224", '柄': "u67c4", '志': "u5fd7", '格': "u683c",
	'造': "u9020", '键': "u952e", '到': "u5230", '色': "se", '进': "u8fdb",
	'样': "u6837", '正': "u6b63", '共': "u5171", '布': "u5e03", '诊': "u8bca",
	'区': "u533a", '短': "u77ed", '败': "u8d25", '含': "u542b", '隙': "u9699",
	'算': "u7b97", '明': "u660e", '深': "shen", '与': "u4e0e", '篇': "u7bc7",
	'实': "u5b9e", '声': "u58f0", '末': "u672b", '下': "u4e0b", '手': "u624b",
	'好': "u597d", '新': "u65b0", '势': "u52bf", '作': "u4f5c", '运': "u8fd0",
}

// 名字 把中文标识符翻成 ASCII 名（逐字拼音拼接，未收录字退化为 uXXXX）。
func 名字(中文 string) string {
	if 中文 == "" {
		return "x"
	}
	出 := ""
	for _, r := range 中文 {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' {
			出 += string(r)
			continue
		}
		if p, ok := 拼音表[r]; ok {
			出 += p + "_"
			continue
		}
		出 += fmt.Sprintf("u%04x", r)
	}
	return 出
}

// 去重名字 用已用表保证同名中文映射出唯一 ASCII 名（冲突时加 _2、_3）。
func DedupName(中文 string, 已用 map[string]bool) string {
	基 := stringsTrim(名字(中文))
	名 := 基
	for i := 2; 已用[名]; i++ {
		名 = fmt.Sprintf("%s_%d", 基, i)
	}
	已用[名] = true
	return 名
}

func stringsTrim(s string) string {
	for len(s) > 0 && s[len(s)-1] == '_' {
		s = s[:len(s)-1]
	}
	if s == "" {
		return "x"
	}
	return s
}

// Name 是 去重名字 的导出包装（降级器需要）。
func Name(中文 string) string { return stringsTrim(名字(中文)) }

// Dedup 暴露去重名字给其它包用。
func Dedup(中文 string, 已用 map[string]bool) string { return DedupName(中文, 已用) }
