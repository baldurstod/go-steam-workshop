package steamworkshop

import "time"

type WorkshopFile struct {
	Publishedfileid string        `json:"publishedfileid" mapstructure:"publishedfileid"`
	Creator         string        `json:"creator" mapstructure:"creator"`
	Title           string        `json:"title" mapstructure:"title"`
	TimeCreated     uint64        `json:"time_created" mapstructure:"time_created"`
	TimeUpdated     uint64        `json:"time_updated" mapstructure:"time_updated"`
	Tags            []WorkshopTag `json:"tags" mapstructure:"tags"`
	FileSize        string        `json:"file_size" mapstructure:"file_size"`
	FileUrl         string        `json:"file_url" mapstructure:"file_url"`
	PreviewUrl      string        `json:"preview_url" mapstructure:"preview_url"`
	Subscriptions   uint64        `json:"subscriptions" mapstructure:"subscriptions"`
	CreatorAppid    uint64        `json:"creator_appid" mapstructure:"consumer_appid"`
	ConsumerAppid   uint64        `json:"consumer_appid" mapstructure:"consumer_appid"`
}

type WorkshopTag struct {
	DisplayName string `json:"display_name" mapstructure:"display_name"`
	Tag         string `json:"tag" mapstructure:"tag"`
}

type WorkshopFileSummary struct {
	Publishedfileid string    `json:"publishedfileid"`
	Creator         string    `json:"creator"`
	Title           string    `json:"title"`
	PreviewUrl      string    `json:"preview_url"`
	TimeCreated     time.Time `json:"time_created"`
	TimeUpdated     time.Time `json:"time_updated"`
	Subscriptions   uint64    `json:"subscriptions"`
	Tags            []string  `json:"tags"`
}
