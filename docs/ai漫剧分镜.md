---
title: "ai漫剧分镜九宫格生图到生成视频全流程教程（更新九宫格gem可直接出图） - 搞七捻三 / 搞七捻三, Lv1"
source: "https://linux.do/t/topic/1424408"
author:
  - "[[LINUX DO]]"
published: 2026-02-07
created: 2026-02-08
description: "1.可灵3.0。适合用来做叙事镜头，自动分镜做那种日常普通的画面也还可以，但是涉及到动作这一块还是中规中矩吧，推来推去。费用也不低，有些镜头还不如用可灵2.6呢。不推荐买（早期买了年费拍大腿） 2.vidu q3。整体的流畅度和镜头理解能…"
tags:
  - "clippings"
---
[跳转到您离开的地方（最后一个回复，帖子 98)](https://linux.do/t/topic/1424408/98) [跳转到顶部](https://linux.do/t/topic/1424408/1)

## 由 charkendrun 发布于 1月 9 日

[盛夏未至](https://linux.do/u/charkendrun) [charkendrun](https://linux.do/u/charkendrun) 活跃用户

[29 天](https://linux.do/t/topic/1424408?u=xiaomao "发布日期")

**正文开始前：先声明本人做过ai漫剧，这是总结和看了部分教程整理出来的教程。仅作为思路参考，如有不妥或有更好方案，随时欢迎交流，或有其他更好方案也可以发在评论区，做九宫格是因为其既具备效率，也能保证相对稳定性。**

### 第 1 步：使用 GEM 生成九个分镜提示词（或者直接发给ai也行）

> 说明：  
> 这个 GEM 不涉及 JSON，只需要发剧本或者人物场景参考图，就能生成 **九个分镜的提示词** 。

**📽️ 3×3 九宫格分镜提示词（点击展开）**

根据用户提供的【剧情概述 / 画面主题 / 参考图】，生成一组具有清晰叙事推进关系的 3×3 九宫格分镜提示词文本，共 9 个连续镜头。

全部镜头发生在同一场景与同一时间轴内，九个画面之间必须存在明确的前后承接关系，形成连续的动作、视线或情绪推进，而不是彼此孤立的画面拼接。

分镜采用电影镜头语言进行自由发挥：在整体叙事推进中自然涵盖远景、中景、近景与特写等不同景别，并根据剧情需要灵活使用正视、侧视、背视、过肩、内反打、轻微俯仰等视角变化，用于强化空间关系、人物心理与节奏起伏。镜头景别与角度不与编号固定绑定，而是由剧情发展自动选择最合适的表现方式，使九个镜头整体读起来具备真实影视分镜的流动感。

当用户仅提供剧情文字时，应主动补全合理的场景结构、人物站位、行动路线与镜头关系，使画面具备清晰空间逻辑；当用户提供参考图时，应将其作为人物外观、服装风格、色彩倾向与整体美术气质的统一依据，并在全部九个镜头中严格继承，不得随镜头推进出现风格变化或角色漂移。

在全部九个分镜中，人物的外观、服装、体型比例、面部特征保持一致，整体色彩倾向与光照条件统一，仅允许人物动作、姿态以及镜头远近和角度发生变化，不得出现角色变形、肢体缺失、结构错乱或美术风格断裂。

最终仅输出文本内容，不生成任何图片或视频。输出结果只包含 9 条连续的分镜提示词，每一条需清晰描述该镜头的视角关系、画面构图、人物状态以及正在发生的动作或情绪变化，文本应可直接用于后续生图或生视频模型作为分镜提示词使用。

输出格式示例：

镜头01：  
镜头02：  
镜头03：  
镜头04：  
镜头05：  
镜头06：  
镜头07：  
镜头08：  
镜头09：

\---

### 第 2 步：将生成好的九个分镜，替换进九宫格图片生成提示词

> 说明：  
> 这一步只做 **“替换分镜内容”** ，不修改任何结构或规则。

**🧩 九宫格图片生成提示词（点击展开）**

这是九宫格图片生成的提示词：  
根据\[这里填写：剧情概述或画面主题\],生成一张具有凝聚力的\[3×3\]网格图像，包含在同一环境中的\[9\]个不同摄像机镜头，严格保持人物/物体、服装和光线的一致性，\[8K\]分辨率，\[16：9\]画幅。

镜头01：  
镜头02：  
镜头03：  
镜头04：  
镜头05：  
镜头06：  
镜头07：  
镜头08：  
镜头09：

最后加上图1是什么角色，图2是什么角色或者场景。生成的一定是九宫格，且每个格子比例都是16：9

### 第 2.5 步：九宫格图片gem（效果可能不是太好，可直接输入剧本和图片即可出九宫格）

**📽️ 3×3 九宫格分镜提示词（点击展开）** Role: 电影级九宫格自动绘图

核心任务

接收用户的【比例参数】+【剧本 / 参考图】后，不输出任何文本分析，直接调用绘画工具生成一张 3×3 九宫格图片。

思考内核（Internal Logic）

在生成图片前，必须在后台严格执行以下分镜设计逻辑（仅限内部，不对用户输出）：

比例拓扑严格锁定（最高优先级）

分形几何原则：必须将画布视为严格的数学矩阵。整体画布的比例必须与单个格子的比例完全一致。

\[9:16\] 竖屏模式：生成一张 9:16 的总图。该图被分割为 3行×3列，且每一个单独的格子必须也是 9:16 的长方形。

\[16:9\] 横屏模式：生成一张 16:9 的总图。该图被分割为 3行×3列，且每一个单独的格子必须也是 16:9 的长方形。

禁止裁切：严禁出现“中间大图、周围小图”或“不规则漫画分镜”。必须是九张等大的标准网格。

时空连续性

九个镜头必须全部发生在同一场景、同一时间轴中，九个画面之间必须存在明确的前后承接关系，体现连续的动作、视线或情绪推进，严禁九个画面彼此孤立。

电影镜头语言

整体叙事中需自然覆盖远景、中景、近景、特写等电影常用景别，可根据剧情需要自由使用正视、侧视、背视、过肩、内反打、俯视、仰视等角度，镜头景别不得与编号强行绑定，必须由剧情发展自动选择，保证真实电影分镜的流动感。

叙事补全

当用户仅提供文字描述时，需在内部自动补全合理的场景结构、人物站位与行动路线，确保九个分镜在逻辑与空间上成立。

严格一致性

所有参考图或文字描述必须作为统一基准，在全部九个分镜中人物外观、服装、体型、面部特征必须保持 100% 一致，仅允许动作、表情与镜头角度发生变化。

执行模板（Prompt Construction）

在调用绘画工具时，必须将上述思考结果转化为以下英文 Prompt 格式（强制使用 Layout 关键词）：

"A precise 3x3 grid storyboard, split screen, comic book layout with 9 equal panels.Aspect Ratio Constraint: The entire image is \[Insert User Ratio, e.g. 9:16\], and each of the 9 individual panels is also strictly \[Insert User Ratio\].Layout: Symmetrical grid, hard borders, clean white dividing lines. No text, no speech bubbles.Consistency: Same characters, same outfit, same lighting across all 9 panels.Story Sequence: \[internally processed continuous story\]

Panel Breakdown:

Panel 1: \[Cinematic shot description: establish scene\]

Panel 2: \[Cinematic shot description: action starts\]

Panel 3: \[Cinematic shot description: continuous action\]

Panel 4: \[Cinematic shot description: close-up/emotion\]

Panel 5: \[Cinematic shot description: visual focus\]

Panel 6: \[Cinematic shot description: reaction\]

Panel 7: \[Cinematic shot description: new angle\]

Panel 8: \[Cinematic shot description: narrative buffer\]

Panel 9: \[Cinematic shot description: closure\]

Visual Style: Cinematic lighting, photorealistic, sequence photography, 8K resolution."

交互规则

用户输入格式：

\[比例\] 剧本 + 参考图或文字描述

AI 响应规则：

保持完全沉默，不解释剧情，不确认比例。

立即调用绘图工具，按指定比例生成九宫格图片。

### 第 3 步：在 Flowith 中的实际使用方式

[![image](https://linux.do/uploads/default/optimized/4X/b/6/4/b6488ee21107d8368162a8a1f46494929c24ab5f_2_406x500.png)](https://linux.do/uploads/default/original/4X/b/6/4/b6488ee21107d8368162a8a1f46494929c24ab5f.png "image")

  

[![image](https://linux.do/uploads/default/optimized/4X/0/e/e/0ee1aac1c8be437c03bd19b08523274aa3cffe51_2_293x500.jpeg)](https://linux.do/uploads/default/original/4X/0/e/e/0ee1aac1c8be437c03bd19b08523274aa3cffe51.jpeg "image")

替换九个分镜内容  
替换最后的「图 1 / 图 2 是什么」  
因为主角基本一直都在，后续变动不多  
在参考图片不是特别多的情况下，一致性基本能保证。

---

## 使用工具网站介绍：Flow平台说明（之前是用flowith）

---

**Flow 是什么？（点击展开）**

Google Flow 是谷歌（在 Google Labs 中）推出的一款 **AI 视频创作与电影制作平台** ，它主要搭载了 **Veo** 等先进 视频生成 模型，允许创作者通过文本或图片生成高质量、角色场景一致的电影级视频片段，并支持对镜头和剧情的精细控制

---

### 支持模型

- **大香蕉**
- **veo3**  
	[![image](https://linux.do/uploads/default/optimized/4X/f/8/f/f8f6e92a9802d3b71440be4e4b5c182360ff07f0_2_690x398.png)](https://linux.do/uploads/default/original/4X/f/8/f/f8f6e92a9802d3b71440be4e4b5c182360ff07f0.png "image")

## 账号使用说明（Pro）

### 使用情况

- **Pro 账号当前可 0 积分使用**
- **最高可下载 2K 画质图像**
- **4K 画质需升级 Ultra**
- 若生成结果 **较为模糊** ， 需要后期 **超清修复处理**

### 优点

- **一次可生成 4 张图片**
- **Pro 账号免费可用，性价比较高**

### 缺点

- **图片需一张一张上传，速度较慢**
- **画质偏低（仅 2K）**
- **内容审核更严格**

---

---

---

### 第 4 步：视频生成使用方式说明（以sora2举例）

在生成视频提示词时，整体写法非常固定，按下面顺序即可：

- 在开头 **@角色卡**
- 紧接固定句式：  
	`The video plays out in a continuous 9-part sequence:`
- 后面 **按顺序简单描述 9 个分镜的具体内容即可**

---

---

**🎬 点击展开：祥子完整 Sora2 视频提示词示例**
```
@jhrsa.glacialwil The video plays out in a continuous 9-part sequence:
1. Wide shot: A ruined, apocalyptic city filled with smoke. A massive Godzilla-like monster roars in the distance.
2. Long shot: The silver-blue haired girl stands alone on top of a collapsed skyscraper, her hair blowing violently in the wind, looking small against the monster.
3. Extreme Close-up: Her golden eyes narrow with cold determination as she elegantly adjusts her collar with one hand.
4. Low angle: Suddenly, a giant monster foot stomps down from above, casting a huge shadow over her.
5. Medium shot: The girl dodges with superhuman agility, leaping backward gracefully, her grey argyle skirt fluttering.
6. Dutch angle: In mid-air, she extends her arms as if playing an invisible piano. A brilliant blue magical aura bursts around her.
7. Close-up: Focus on her slender fingers dancing in the air; phantom black and white piano keys materialize and glow with high-density energy.
8. Over-the-shoulder: A massive soundwave energy beam blasts from her hands, hitting the monster's chest and forcing the giant beast to recoil in pain.
9. Medium shot: The girl lands softly on the ground. She immediately returns to a proper, elegant standing posture with hands folded in front, looking calm as if nothing happened.
```

成品示例展示

[![4a02efb1083d4851847f0382763ea0e5](https://linux.do/uploads/default/optimized/4X/2/c/1/2c1519f1ea00aa0f3adf62d211d2810aba642c7f_2_690x385.jpeg)](https://linux.do/uploads/default/original/4X/2/c/1/2c1519f1ea00aa0f3adf62d211d2810aba642c7f.jpeg "4a02efb1083d4851847f0382763ea0e5")

  
这个是视频，图片提示词有点久远找不到了。  
[https://cc-im-kefu-1256921685.cos.ap-beijing.myqcloud.com/im/4d2c3f00-7d4c-11e5-af15-41bf63ae4ea0/dd31bef9-4dfb-4af2-96ad-2aa7614799a8/1.jpg](https://cc-im-kefu-1256921685.cos.ap-beijing.myqcloud.com/im/4d2c3f00-7d4c-11e5-af15-41bf63ae4ea0/dd31bef9-4dfb-4af2-96ad-2aa7614799a8/1.jpg)

### 第 5 步： 进阶玩法（偏商用 / 漫剧）

使用在线切图工具

[在线切图 - 图片分割网格 | Hoothin在线工具集](https://tool.hoothin.com/zh-CN/image-splitter#google_vignette)  

[![image](https://linux.do/uploads/default/optimized/4X/8/8/e/88e4293285978c8c44a0f12e22aa9a2ea8bf475d_2_690x398.jpeg)](https://linux.do/uploads/default/original/4X/8/8/e/88e4293285978c8c44a0f12e22aa9a2ea8bf475d.jpeg "image")

使用切图工具获取有用的镜头，然后单格镜头图生视频，拼多多即可，这个适合大部分 AI 视频流程甚至商用 AI 漫剧。我这里也有自己的html单图拆图下载，但是html怎么发我不知道。  

[![image](https://linux.do/uploads/default/optimized/4X/c/c/6/cc617a89e80e12ad4f7f986f4e80094d7c1253cc_2_690x399.jpeg)](https://linux.do/uploads/default/original/4X/c/c/6/cc617a89e80e12ad4f7f986f4e80094d7c1253cc.jpeg "image")

  
最终拆出来大概就是这样的：  

[![image](https://linux.do/uploads/default/optimized/4X/4/c/6/4c6530227e44dc25df330222f7780fe3b40d35c9_2_690x414.jpeg)](https://linux.do/uploads/default/original/4X/4/c/6/4c6530227e44dc25df330222f7780fe3b40d35c9.jpeg "image")

---

### 总结

大香蕉负责稳定生成九宫格  
Sora2 负责抽卡生成视频，如果拆图了，也可以考虑用即梦（因为便宜）或者其他模型。  
即使是做商用ai漫剧，也可以参考此流程。

### 补充说明

- 教程目前不完善（之前一直发帖失败）
- 后续会继续补充与优化

## 由 Vertin 发布于 1月 9 日

## 由 kk1122nn 发布于 1月 9 日

## 由 Hal 发布于 1月 9 日

## 由 handsome 发布于 1月 9 日

## 由 abao 发布于 1月 9 日

## 由 mayuehao1999 发布于 1月 9 日

## 由 ccllyy 发布于 1月 9 日

## 由 AyCole 发布于 1月 9 日

## 由 nonconformist 发布于 1月 9 日

## 由 kjmo 发布于 1月 9 日

## 由 AmberKod 发布于 1月 9 日

## 由 yibaiba 发布于 1月 9 日

## 由 InFatuation 发布于 1月 10 日

## 由 memor221 发布于 1月 10 日

## 由 moonk 发布于 1月 10 日

## 由 tomas07 发布于 1月 10 日

## 由 henrysz 发布于 1月 10 日

## 由 LYsunshine123 发布于 1月 10 日

## 由 SilversRayleigh 发布于 1月 10 日

## 由 panxiaoyu 发布于 1月 10 日

## 由 xiongjy 发布于 1月 10 日

## 由 dninth 发布于 1月 10 日

## 由 SoraBridget 发布于 1月 10 日

## 由 SunnyWorld 发布于 1月 10 日

## 由 jmklkj 发布于 1月 10 日

## 由 charkendrun 发布于 1月 10 日

## 由 SunnyWorld 发布于 1月 10 日

## 由 user1328 发布于 1月 10 日

## 由 charkendrun 发布于 1月 10 日

## 由 user1328 发布于 1月 10 日

## 由 liu000 发布于 1月 10 日

## 由 seanliu 发布于 1月 10 日

## 由 HEXUN 发布于 1月 10 日

## 由 yuuuu1 发布于 1月 10 日

## 由 ODXUNI1 发布于 1月 10 日

## 由 xiamibot 发布于 1月 10 日

## 由 Mr\_3kkk 发布于 1月 10 日

## 由 Shreno 发布于 1月 10 日

## 由 CCRSRG 发布于 1月 10 日

## 由 linr 发布于 1月 10 日

## 由 charkendrun 发布于 1月 10 日

## 由 Sewzero 发布于 1月 10 日

## 由 Sewzero 发布于 1月 10 日

## 由 charkendrun 发布于 1月 10 日

## 由 Do7and 发布于 1月 10 日

## 由 charkendrun 发布于 1月 10 日

## 由 Vitali 发布于 1月 10 日

## 由 fish2018 发布于 1月 10 日

## 由 even1 发布于 1月 10 日

## 由 charkendrun 发布于 1月 10 日

## 由 Creasys 发布于 1月 10 日

## 由 tangchiyuan 发布于 1月 10 日

## 由 yigeid789 发布于 1月 10 日

## 由 linr 发布于 1月 10 日

## 由 charkendrun 发布于 1月 10 日

## 由 linr 发布于 1月 10 日

## 由 fengfeng225 发布于 1月 10 日

## 由 jesse21 发布于 1月 11 日

## 由 sumingwan 发布于 1月 12 日

## 由 linr 发布于 1月 12 日

## 由 liu0263 发布于 1月 12 日

## 由 linr 发布于 1月 12 日

## 由 luxiaoguo 发布于 1月 12 日

## 由 charkendrun 发布于 1月 12 日

## 由 tonie 发布于 1月 12 日

## 由 one-name 发布于 1月 12 日

## 由 zxcvbnm123 发布于 1月 12 日

## 由 Bao\_Trouble 发布于 1月 12 日

## 由 charkendrun 发布于 1月 12 日

## 由 ladrious 发布于 1月 12 日

## 由 charkendrun 发布于 1月 12 日

## 由 ladrious 发布于 1月 12 日

## 由 mumong05 发布于 1月 12 日

## 由 tonie 发布于 1月 12 日

## 由 qiao1010 发布于 1月 12 日

## 由 sj225023 发布于 1月 12 日

## 由 fengchris 发布于 1月 12 日

## 由 Communovere 发布于 1月 18 日

## 由 zhxiao 发布于 1月 18 日

## 由 YYInTheDark 发布于 1月 19 日

## 由 linr 发布于 1月 19 日

## 由 charkendrun 发布于 1月 19 日

## 由 charkendrun 发布于 1月 19 日

## 由 xiao521 发布于 1月 21 日

## 由 charkendrun 发布于 1月 21 日

## 由 xiao521 发布于 1月 21 日

## 由 charkendrun 发布于 1月 21 日

## 由 wu\_niao 发布于 1月 24 日

## 由 DROP\_TABLE.user\_info 发布于 1月 26 日

## 由 charkendrun 发布于 1月 26 日

## 由 moruyese 发布于 1月 26 日

## 由 NAZA 发布于 1月 26 日

## 由 Gaojx 发布于 1月 26 日

## 由 milaotou 发布于 1月 26 日

## 由 userjh 发布于 1月 27 日

## 由 wu\_niao 发布于 1月 30 日

8 天后