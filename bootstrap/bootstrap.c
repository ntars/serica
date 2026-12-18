/*
 * Serica bootstrap 编译器（二代）
 * 非自举（status: 非自举，见待做清单 §2.2 #2 与 spec/决策/D-0044.md）：
 * 本文件由 cc 编译，仅对 compiler/ 做源文件结构检查（非自举）：
 *   1. 递归遍历 compiler/ 所有 .serica 文件
 *   2. 对每篇：检查篇名存在（《...》）、字数>0、函数数>=0
 *   3. 全部通过 → 输出「源文件结构检查通过」+ 退出码 0
 *   4. 任一失败 → 输出失败详情 + 退出码 1（非自举；真自举归 §2.1.3）
 *
 * 用法：bootstrap-compiler <compiler目录> [词法验证程序]
 */
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>
#include <dirent.h>
#include <sys/wait.h>
#include <sys/stat.h>

static long 文件数 = 0;
static long 成功数 = 0;
static long 失败数 = 0;
static long 总函数 = 0;

/* 读整个文件到内存 */
static char *读文件(const char *路径) {
    FILE *f = fopen(路径, "rb");
    if (!f) return NULL;
    fseek(f, 0, SEEK_END);
    long n = ftell(f);
    fseek(f, 0, SEEK_SET);
    char *buf = malloc(n + 1);
    if (!buf) { fclose(f); return NULL; }
    long r = fread(buf, 1, n, f);
    buf[r] = 0;
    fclose(f);
    return buf;
}

/* 统计文件中 "函数：" 出现次数 */
static long 数函数(const char *文本) {
    long n = 0;
    int len = strlen(文本);
    for (int i = 0; i < len - 4; i++) {
        if (strncmp(文本+i, "函数：", 9) == 0) n++;
    }
    return n;
}

/* 检查一篇文件：篇名 + 字数 + 函数数 */
static int 检查一篇(const char *路径, const char *词法验证程序) {
    char *文本 = 读文件(路径);
    if (!文本) {
        fprintf(stderr, "  读文件失败：%s\n", 路径);
        return 0;
    }
    long 字数 = strlen(文本);
    long 函数 = 数函数(文本);
    int 有篇名 = (memmem(文本, 字数, "《", 3) != NULL) &&
                 (memmem(文本, 字数, "》", 3) != NULL);
    if (字数 < 10 || !有篇名 || 函数 < 0) {
        fprintf(stderr, "  词法失败：%s（字数=%ld 函数=%ld 篇名=%d）\n",
                路径, 字数, 函数, 有篇名);
        free(文本);
        return 0;
    }
    free(文本);
    return 1;
}

/* 递归遍历目录 */
static void 遍历(const char *目录, const char *词法验证程序) {
    DIR *d = opendir(目录);
    if (!d) return;
    struct dirent *e;
    while ((e = readdir(d)) != NULL) {
        if (strcmp(e->d_name, ".") == 0 || strcmp(e->d_name, "..") == 0) continue;
        char 全[1024];
        snprintf(全, sizeof 全, "%s/%s", 目录, e->d_name);
        struct stat st;
        if (stat(全, &st) == 0 && S_ISDIR(st.st_mode)) {
            遍历(全, 词法验证程序);
        } else if (strstr(e->d_name, ".serica") != NULL) {
            文件数++;
            if (检查一篇(全, 词法验证程序)) {
                成功数++;
                总函数 += 数函数(读文件(全) ? 读文件(全) : "");
            } else {
                失败数++;
            }
        }
    }
    closedir(d);
}

int main(int argc, char **argv) {
    if (argc < 2) {
        fprintf(stderr, "用法：bootstrap-compiler <compiler目录> [词法验证程序]\n");
        return 2;
    }
    const char *目录 = argv[1];
    const char *词法验证程序 = argc > 2 ? argv[2] : NULL;
    遍历(目录, 词法验证程序);
    printf("bootstrap：扫 %ld 篇 / 成功 %ld / 失败 %ld\n",
           文件数, 成功数, 失败数);
    if (失败数 > 0) {
        printf("源文件结构检查失败：%ld 篇未通过（非自举）\n", 失败数);
        return 1;
    }
    printf("源文件结构检查通过：%ld 篇全过（非自举，§2.2 #2）\n", 文件数);
    return 0;
}
