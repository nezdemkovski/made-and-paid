package documents

import "app/models"

var covers = map[models.HeaderCover][]CoverPath{
	models.HeaderCover1: {
		{"M0 0H600V20L300 150Z", "1"},
		{"M0 0H260L330 150Z", "0.55"},
		{"M120 0H420L300 150Z", "0.35"},
	},
	models.HeaderCover2: {
		{"M0 0H600V60C480 120 380 20 260 70S60 130 0 90Z", "1"},
		{"M0 0H600V90C470 140 350 50 240 100S70 150 0 120Z", "0.4"},
	},
	models.HeaderCover3: {
		{"M0 0H600V40L0 120Z", "1"},
		{"M0 0H600V70L0 150Z", "0.35"},
	},
	models.HeaderCover4: {
		{"M0 0H600V90L520 40L440 110L340 30L250 100L160 50L80 120L0 70Z", "1"},
		{"M0 0H600V120L500 70L400 140L300 60L200 130L100 80L0 140Z", "0.35"},
	},
	models.HeaderCover5: {
		{"M0 0H600V50C500 50 450 110 300 110S100 50 0 50Z", "1"},
		{"M0 0H600V80C500 80 450 140 300 140S100 80 0 80Z", "0.3"},
	},
	models.HeaderCover6: {
		{"M0 0H600V100C450 130 150 60 0 110Z", "1"},
	},
	models.HeaderCover7: {
		{"M0 0H600V60L570 90L540 60L510 90L480 60L450 90L420 60L390 90L360 60L330 90L300 60L270 90L240 60L210 90L180 60L150 90L120 60L90 90L60 60L30 90L0 60Z", "1"},
	},
	models.HeaderCover8: {
		{"M0 0H600V70C520 110 430 110 350 80S170 30 0 90Z", "1"},
		{"M0 0H600V100C540 140 420 140 330 110S150 70 0 130Z", "0.45"},
		{"M0 0H600V130C520 150 400 150 300 135S100 110 0 150Z", "0.2"},
	},
	models.HeaderCover9: {
		{"M600 0V150L380 0Z", "1"},
		{"M0 0H220L0 150Z", "1"},
		{"M220 0H380L300 70Z", "0.4"},
	},
	models.HeaderCover10: {
		{"M0 0H600V45H0Z", "1"},
	},
}

func coverOf(cover models.HeaderCover) []CoverPath {
	if paths, ok := covers[cover]; ok {
		return paths
	}
	return covers[models.HeaderCover1]
}
