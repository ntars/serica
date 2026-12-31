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
	'源': "yuan", '全': "quan", '局': "ju", '部': "bu", '致': "zhi", '达': "da",
	'已': "yi", '支': "zhi", '里': "li", '误': "wu", '义': "yi", '析': "xi",
	'基': "ji", '必': "bi", '识': "shi", '态': "tai", '须': "xu", '期': "qi",
	'言': "yan", '签': "qian", '持': "chi", '能': "neng", '状': "zhuang", '赋': "fu",
	'同': "tong", '把': "ba", '临': "lin", '报': "bao", '检': "jian", '现': "xian",
	'失': "shi", '登': "deng", '需': "xu", '构': "gou", '见': "jian", '息': "xi",
	'补': "bu", '没': "mei", '占': "zhan", '员': "yuan", '自': "zi", '射': "she",
	'这': "zhe", '会': "hui", '望': "wang", '译': "yi", '保': "bao", '先': "xian",
	'消': "xiao", '缺': "que", '验': "yan", '改': "gai", '包': "bao", '界': "jie",
	'推': "tui", '示': "shi", '提': "ti", '由': "you", '带': "dai", '境': "jing",
	'括': "kuo", '被': "bei", '寄': "ji", '版': "ban", '扫': "sao", '简': "jian",
	'归': "gui", '就': "jiu", '题': "ti", '任': "ren", '移': "yi", '给': "gei",
	'命': "ming", '落': "luo", '少': "shao", '升': "sheng", '代': "dai", '完': "wan",
	'初': "chu", '显': "xian", '头': "tou", '做': "zuo", '清': "qing", '协': "xie",
	'务': "wu", '载': "zai", '非': "fei", '走': "zou", '们': "men", '链': "lian",
	'片': "pian", '许': "xu", '异': "yi", '决': "jue", '打': "da", '闭': "bi",
	'都': "dou", '描': "miao", '约': "yue", '所': "suo", '应': "ying", '缓': "huan",
	'优': "you", '染': "ran", '角': "jiao", '库': "ku", '映': "ying", '具': "ju",
	'吃': "chi", '始': "shi", '述': "shu", '渲': "xuan", '泛': "fan", '跨': "kua",
	'了': "le", '多': "duo", '确': "que", '终': "zhong", '认': "ren", '再': "zai",
	'留': "liu", '直': "zhi", '轮': "lun", '允': "yun", '冻': "dong", '两': "liang",
	'校': "xiao", '之': "zhi", '域': "yu", '默': "mo", '来': "lai", '证': "zheng",
	'冲': "chong", '独': "du", '嵌': "qian", '每': "mei", '从': "cong", '降': "jiang",
	'递': "di", '它': "ta", '工': "gong", '侧': "ce", '溢': "yi", '掉': "diao",
	'依': "yi", '增': "zeng", '限': "xian", '看': "kan", '越': "yue", '负': "fu",
	'问': "wen", '也': "ye", '辅': "fu", '助': "zhu", '但': "dan", '台': "tai",
	'印': "yin", '关': "guan", '让': "rang", '缩': "suo", '赖': "lai", '章': "zhang",
	'旧': "jiu", '机': "ji", '遍': "bian", '荷': "he", '固': "gu", '汉': "han",
	'历': "li", '际': "ji", '唯': "wei", '尔': "er", '议': "yi", '免': "mian",
	'修': "xiu", '触': "chu", '裁': "cai", '准': "zhun", '逐': "zhu", '律': "lv",
	'使': "shi", '而': "er", '退': "tui", '帧': "zhen", '物': "wu", '向': "xiang",
	'偏': "pian", '切': "qie", '捕': "bu", '获': "huo", '纯': "chun", '装': "zhuang",
	'案': "an", '盖': "gai", '响': "xiang", '受': "shou", '信': "xin", '辑': "ji",
	'倍': "bei", '覆': "fu", '冒': "mao", '研': "yan", '翻': "fan", '管': "guan",
	'静': "jing", '更': "geng", '相': "xiang", '隐': "yin", '裸': "luo", '逻': "luo",
	'尖': "jian", '送': "song", '跑': "pao", '安': "an", '底': "di", '属': "shu",
	'才': "cai", '控': "kong", '足': "zu", '说': "shuo", '互': "hu", '禁': "jin",
	'即': "ji", '超': "chao", '功': "gong", '哈': "ha", '享': "xiang", '意': "yi",
	'浮': "fu", '各': "ge", '副': "fu", '希': "xi", '候': "hou", '身': "shen",
	'该': "gai", '额': "e", '阶': "jie", '臂': "bi", '影': "ying", '效': "xiao",
	'策': "ce", '创': "chuang", '绑': "bang", '核': "he", '满': "man", '种': "zhong",
	'拼': "pin", '隔': "ge", '网': "wang", '范': "fan", '混': "hun", '卫': "wei",
	'折': "zhe", '逗': "dou", '拆': "chai", '仍': "reng", '扩': "kuo", '遮': "zhe",
	'精': "jing", '储': "chu", '传': "chuan", '顿': "dun", '守': "shou", '继': "ji",
	'此': "ci", '蔽': "bi", '访': "fang", '拒': "ju", '穷': "qiong", '围': "wei",
	'突': "tu", '随': "sui", '窄': "zhai", '拿': "na", '还': "hai", '剩': "sheng",
	'何': "he", '叠': "die", '户': "hu", '事': "shi", '靠': "kao", '兜': "dou",
	'维': "wei", '豁': "huo", '丢': "diu", '坏': "huai", '份': "fen", '服': "fu",
	'漏': "lou", '活': "huo", '填': "tian", '典': "dian", '供': "gong", '象': "xiang",
	'邻': "lin", '话': "hua", '避': "bi", '音': "yin", '封': "feng", '护': "hu",
	'普': "pu", '跟': "gen", '压': "ya", '宏': "hong", '络': "luo", '略': "lve",
	'斥': "chi", '迭': "die", '经': "jing", '远': "yuan", '兼': "jian", '告': "gao",
	'张': "zhang", '门': "men", '住': "zhu", '仓': "cang", '板': "ban", '拦': "lan",
	'若': "ruo", '然': "ran", '绿': "lv", '书': "shu", '划': "hua",
	'绕': "rao", '近': "jin", '塞': "sai", '启': "qi", '框': "kuang", '至': "zhi",
	'聚': "ju", '幕': "mu", '因': "yin", '人': "ren", '弃': "qi", '激': "ji",
	'术': "shu", '硬': "ying", '弹': "dan", '暂': "zan", '价': "jia", '附': "fu",
	'景': "jing", '考': "kao", '泄': "xie", '省': "sheng", '废': "fei", '剥': "bo",
	'白': "bai", '碍': "ai", '航': "hang", '史': "shi", '某': "mou", '游': "you",
	'刷': "shua", '恰': "qia", '恢': "hui", '力': "li", '权': "quan", '你': "ni",
	'抬': "tai", '心': "xin", '挂': "gua", '防': "fang", '阈': "yu", '么': "me",
	'永': "yong", '强': "qiang", '红': "hong", '阻': "zu", '舍': "she", '仅': "jin",
	'专': "zhuan", '既': "ji", '又': "you", '冠': "guan", '密': "mi", '阳': "yang",
	'阴': "yin", '拉': "la", '些': "xie", '紧': "jin", '页': "ye", '旋': "xuan",
	'擎': "qing", '像': "xiang", '脚': "jiao", '耗': "hao", '低': "di", '架': "jia",
	'及': "ji", '公': "gong", '老': "lao", '尽': "jin", '幂': "mi", '悬': "xuan",
	'拍': "pai", '滑': "hua", '背': "bei", '警': "jing", '础': "chu", '风': "feng",
	'软': "ruan", '探': "tan", '父': "fu", '叉': "cha", '烟': "yan", '钮': "niu",
	'击': "ji", '搬': "ban", '往': "wang", '克': "ke", '隆': "long", '堆': "dui",
	'菜': "cai", '授': "shou", '纳': "na", '央': "yang", '便': "bian", '充': "chong",
	'客': "ke", '科': "ke", '驱': "qu", '秀': "xiu", '摊': "tan", '夹': "jia",
	'桩': "zhuang", '稳': "wen", '拷': "kao", '净': "jing", '投': "tou", '透': "tou",
	'照': "zhao", '着': "zhe", '恒': "heng", '早': "zao", '忽': "hu", '场': "chang",
	'天': "tian", '踪': "zong", '择': "ze", '卅': "sa", '剪': "jian", '贝': "bei",
	'借': "jie", '干': "gan", '戳': "chuo", '破': "po", '遇': "yu", '死': "si",
	'光': "guang", '竞': "jing", '残': "can", '廿': "nian", '摘': "zhai", '东': "dong",
	'休': "xiu", '眠': "mian", '另': "ling", '批': "pi", '粘': "zhan", '争': "zheng",
	'悄': "qiao", '审': "shen", '淡': "dan", '倒': "dao", '世': "shi", '宇': "yu",
	'宙': "zhou", '私': "si", '污': "wu", '峰': "feng", '够': "gou", '跃': "yue",
	'颜': "yan", '炸': "zha", '迟': "chi", '穿': "chuan", '教': "jiao", '浅': "qian",
	'龄': "ling", '国': "guo", '铺': "pu", '饰': "shi", '矩': "ju", '演': "yan",
	'鸿': "hong", '蒙': "meng", '簇': "cu", '快': "kuai", '族': "zu", '撞': "zhuang",
	'什': "shen", '窗': "chuang", '称': "cheng", '责': "ze", '派': "pai", '绪': "xu",
	'崩': "beng", '故': "gu", '擦': "ca", '适': "shi", '骤': "zhou", '谁': "shui",
	'阿': "a", '卡': "ka", '抽': "chou", '军': "jun", '饱': "bao", '署': "shu",
	'祖': "zu", '陷': "xian", '西': "xi", '孤': "gu", '承': "cheng", '几': "ji",
	'却': "que", '御': "yu", '款': "kuan", '费': "fei", '暴': "bao", '视': "shi",
	'播': "bo", '栏': "lan", '猜': "cai", '喂': "wei", '英': "ying", '箭': "jian",
	'糖': "tang", '伯': "bo", '尺': "chi", '寸': "cun", '暗': "an", '亮': "liang",
	'滚': "gun", '血': "xue", '叫': "jiao", '骨': "gu", '殊': "shu", '笼': "long",
	'虚': "xu", '挪': "nuo", '漂': "piao", '吞': "tun", '想': "xiang", '尚': "shang",
	'露': "lu", '碰': "peng", '箱': "xiang", '凡': "fan", '呈': "cheng", '况': "kuang",
	'托': "tuo", '溃': "kui", '迷': "mi", '哪': "na", '违': "wei", '松': "song",
	'详': "xiang", '斜': "xie", '杠': "gang", '脱': "tuo", '花': "hua", '热': "re",
	'亚': "ya", '栅': "zha", '极': "ji", '焦': "jiao", '圈': "quan", '捏': "nie",
	'钥': "yao", '蓝': "lan", '香': "xiang", '蕉': "jiao", '油': "you", '锚': "mao",
	'贪': "tan", '割': "ge", '幅': "fu", '健': "jian", '壮': "zhuang", '劈': "pi",
	'观': "guan", '拟': "ni", '债': "zhai", '戏': "xi", '阵': "zhen", '镜': "jing",
	'凑': "cou", '估': "gu", '兆': "zhao", '损': "sun", '怎': "zen", '将': "jiang",
	'职': "zhi", '歧': "qi", '延': "yan", '习': "xi", '水': "shui", '刚': "gang",
	'纪': "ji", '措': "cuo", '旦': "dan", '危': "wei", '险': "xian", '垃': "la",
	'圾': "ji", '垂': "chui", '车': "che", '壳': "ke", '施': "shi", '销': "xiao",
	'杂': "za", '匿': "ni", '粗': "cu", '苹': "ping", '般': "ban", '旗': "qi",
	'婪': "lan", '迁': "qian", '细': "xi", '察': "cha", '矛': "mao", '盾': "dun",
	'览': "lan", '溯': "su", '谎': "huang", '严': "yan", '毫': "hao", '懂': "dong",
	'懒': "lan", '抄': "chao", '冗': "rong", '宿': "su", '惯': "guan", '叶': "ye",
	'凭': "ping", '哨': "shao", '兵': "bing", '办': "ban", '家': "jia", '很': "hen",
	'辞': "ci", '巴': "ba", '恶': "e", '挡': "dang", '吗': "ma", '思': "si",
	'众': "zhong", '美': "mei", '伊': "yi", '躲': "duo", '沿': "yan", '渡': "du",
	'今': "jin", '座': "zuo", '淆': "xiao", '练': "lian", '佳': "jia", '订': "ding",
	'站': "zhan", '料': "liao", '社': "she", '治': "zhi", '媒': "mei", '监': "jian",
	'听': "ting", '勘': "kan", '勿': "wu", '担': "dan", '谚': "yan", '曾': "ceng",
	'竖': "shu", '糊': "hu", '稿': "gao", '握': "wo", '太': "tai", '慢': "man",
	'乱': "luan", '薄': "bao", '伪': "wei", '付': "fu", '牛': "niu", '宁': "ning",
	'楚': "chu", '训': "xun", '病': "bing", '灶': "zao", '味': "wei", '招': "zhao",
	'胜': "sheng", '晚': "wan", '侥': "jiao", '幸': "xing", '竟': "jing", '气': "qi",
	'灯': "deng", '糟': "zao", '撤': "che", '涉': "she", '爬': "pa", '抢': "qiang",
	'我': "wo", '德': "de", '俄': "e", '夫': "fu", '勒': "lei", '姆': "mu",
	'讷': "ne", '哦': "o", '坡': "po", '乌': "wu", '吴': "wu", '尤': "you",
	'兹': "zi", '尿': "niao", '品': "pin", '携': "xie", '忍': "ren", '挑': "tiao",
	'桶': "tong", '坑': "keng", '洽': "qia", '韩': "han", '神': "shen", '秘': "mi",
	'李': "li", '惰': "duo", '藏': "cang", '摸': "mo", '拓': "tuo", '备': "bei",
	'岁': "sui", '感': "gan", '渐': "jian", '丧': "sang", '盘': "pan", '资': "zi",
	'滞': "zhi", '纂': "zuan", '醒': "xing", '久': "jiu", '铸': "zhu", '伤': "shang",
	'业': "ye", '官': "guan", '笔': "bi", '威': "wei", '质': "zhi", '南': "nan",
	'敛': "lian", '贴': "tie", '遗': "yi", '抵': "di", '玩': "wan", '闲': "xian",
	'云': "yun", '悖': "bei", '概': "gai", '念': "nian",
	'似': "si", '冬': "dong", '刀': "dao", '勾': "gou", '夏': "xia", '春': "chun", '母': "mu", '民': "min", '洞': "dong", '痕': "hen", '益': "yi", '秋': "qiu", '粒': "li", '罕': "han", '脏': "zang", '衡': "heng", '裂': "lie", '途': "tu", '野': "ye", '闰': "run", '阅': "u9605", '魔': "u9b54",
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
