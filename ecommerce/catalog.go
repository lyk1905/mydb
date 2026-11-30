package main

import "strings"

// Sample catalog baked into the server. Prices are in fen (1/100 yuan).
var categories = []string{"茶器", "织物", "香氛", "文具"}

type Product struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Category    string `json:"category"`
	PriceCents  int    `json:"priceCents"`
	Summary     string `json:"summary"`
	Description string `json:"description"`
	Material    string `json:"material"`
	Origin      string `json:"origin"`
	Stock       int    `json:"stock"`
	Tone        int    `json:"-"`
}

func (p Product) InStock() bool { return p.Stock > 0 }

var products = []Product{
	{
		ID: "celadon-gaiwan", Name: "青瓷盖碗", Category: "茶器", PriceCents: 26800, Tone: 0,
		Summary:     "龙泉影青，薄胎，三人共用刚好。",
		Description: "胎体透光，釉色像雨后的湖面。盖沿留了一小段无釉，方便单手揭盖。容量约 150 毫升，适合岩茶和熟普。",
		Material:    "青瓷", Origin: "浙江龙泉", Stock: 8,
	},
	{
		ID: "white-tea-cups", Name: "白瓷品茗杯", Category: "茶器", PriceCents: 18600, Tone: 3,
		Summary:     "一组四只，杯口薄，托得住香气。",
		Description: "杯子略微收口，闻香的时候气味会聚在杯沿。四只的釉色一致，适合当作日常待客的一套。",
		Material:    "白瓷", Origin: "江西景德镇", Stock: 14,
	},
	{
		ID: "yixing-pot", Name: "紫砂小壶", Category: "茶器", PriceCents: 42000, Tone: 4,
		Summary:     "朱泥小品，一手壶，出水流得干净。",
		Description: "容量约 90 毫升，壶嘴短而直，断水利落。壶身没有多余装饰，适合泡单丛和岩茶。每把的泥色会有细微差别。",
		Material:    "朱泥", Origin: "江苏宜兴", Stock: 3,
	},
	{
		ID: "hemp-tote", Name: "手工麻布托特", Category: "织物", PriceCents: 15800, Tone: 1,
		Summary:     "原色苎麻，袋口能站住，装一本书和一袋水果。",
		Description: "布面能看见麻的颗粒。提带加了棉衬，肩上不会勒。洗过之后会更软，尺寸大约 38 × 32 厘米。",
		Material:    "苎麻", Origin: "四川隆昌", Stock: 11,
	},
	{
		ID: "grass-scarf", Name: "草木染围巾", Category: "织物", PriceCents: 23600, Tone: 5,
		Summary:     "柿漆与栀子叠染，颜色会随日晒慢慢变暖。",
		Description: "羊毛与丝混纺，一条的重量刚好盖在肩上。染料来自柿漆和栀子，没有两块布的纹路完全相同。",
		Material:    "羊毛、丝", Origin: "云南大理", Stock: 6,
	},
	{
		ID: "linen-runner", Name: "亚麻桌旗", Category: "织物", PriceCents: 12800, Tone: 1,
		Summary:     "水洗亚麻，边是手工卷边，铺在木桌上很安静。",
		Description: "长度 180 厘米，适合四到六人的餐桌。水洗之后不再发硬，褶痕也是它的样子，不必熨平。",
		Material:    "亚麻", Origin: "浙江桐乡", Stock: 0,
	},
	{
		ID: "cedar-incense", Name: "雪松线香", Category: "香氛", PriceCents: 6800, Tone: 2,
		Summary:     "一盒四十支，气味干、凉，像雨后的木棚。",
		Description: "没有花香精油，只有雪松木粉。一支大约能烧二十分钟。适合傍晚把窗户留一条缝时点。",
		Material:    "雪松木粉", Origin: "福建", Stock: 22,
	},
	{
		ID: "citrus-candle", Name: "柑橘大豆蜡", Category: "香氛", PriceCents: 9800, Tone: 2,
		Summary:     "青柑皮和少量橙花，燃烧后屋子是清的。",
		Description: "大豆蜡，木芯。前调是刚剥开的青柑，底里有一点橙花。燃烧时间大约 28 小时，蜡杯可以留下插枝。",
		Material:    "大豆蜡", Origin: "上海", Stock: 9,
	},
	{
		ID: "tuberose-oil", Name: "晚香玉精油", Category: "香氛", PriceCents: 16800, Tone: 4,
		Summary:     "滚珠 8 毫升，夜晚用，气味浓但收得快。",
		Description: "晚香玉单方，稀释在荷荷巴油里。涂在腕侧就够，不要叠在毛衣领口上。开封后建议半年内用完。",
		Material:    "晚香玉、荷荷巴", Origin: "广东", Stock: 7,
	},
	{
		ID: "brass-bookmark", Name: "黄铜书签", Category: "文具", PriceCents: 4800, Tone: 2,
		Summary:     "一片薄铜，夹在页里会慢慢长出深色。",
		Description: "厚度不到一毫米，不会把书撑变形。没有镀层，指纹和空气会让它变暗，这是预期中的变化。",
		Material:    "黄铜", Origin: "广东中山", Stock: 30,
	},
	{
		ID: "cotton-notebook", Name: "棉线笔记本", Category: "文具", PriceCents: 5600, Tone: 5,
		Summary:     "裸脊锁线，纸张偏暖，钢笔不会立刻洇开。",
		Description: "A5，96 页，内页是 100 克暖白纸。可以摊平。封面是未漂白的棉纸板，边角会先旧。",
		Material:    "棉纸板、木浆纸", Origin: "安徽泾县", Stock: 18,
	},
	{
		ID: "walnut-holder", Name: "黑胡桃笔筒", Category: "文具", PriceCents: 11200, Tone: 0,
		Summary:     "一段实木，内壁打磨到能看见细纹。",
		Description: "直径 8 厘米，能放下十几支笔。木油只涂了很薄的一层，水渍要及时擦。每只的木纹都不重复。",
		Material:    "黑胡桃", Origin: "东北", Stock: 5,
	},
}

func findProduct(id string) (Product, bool) {
	for _, product := range products {
		if product.ID == id {
			return product, true
		}
	}
	return Product{}, false
}

func knownCategory(category string) bool {
	if category == "" {
		return true
	}
	for _, name := range categories {
		if name == category {
			return true
		}
	}
	return false
}

func filterProducts(category, query string) []Product {
	matched := make([]Product, 0, len(products))
	for _, product := range products {
		if category != "" && product.Category != category {
			continue
		}
		if query != "" && !containsQuery(product, query) {
			continue
		}
		matched = append(matched, product)
	}
	return matched
}

func containsQuery(product Product, query string) bool {
	haystack := strings.ToLower(product.Name + " " + product.Summary + " " + product.Description + " " + product.Material + " " + product.Origin + " " + product.Category)
	return strings.Contains(haystack, strings.ToLower(query))
}

func relatedProducts(product Product, limit int) []Product {
	related := make([]Product, 0, limit)
	for _, candidate := range products {
		if candidate.ID == product.ID || candidate.Category != product.Category {
			continue
		}
		related = append(related, candidate)
		if len(related) == limit {
			break
		}
	}
	return related
}
