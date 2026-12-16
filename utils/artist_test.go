package utils

import "testing"

func TestFormatArtistDetailsCatalog(t *testing.T) {
	songs := []interface{}{map[string]interface{}{"id": "song-id", "song": "Song"}}
	albums := []interface{}{map[string]interface{}{
		"albumid": "123", "album": "Album", "imageUrl": "https://example.com/image.jpg",
		"url": "https://www.jiosaavn.com/album/album/token",
	}}

	for _, tc := range []struct {
		name          string
		songs, albums interface{}
	}{
		{"wrapped", map[string]interface{}{"songs": songs, "total": 100}, map[string]interface{}{"albums": albums}},
		{"legacy arrays", songs, albums},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := FormatArtistDetails(map[string]interface{}{"topSongs": tc.songs, "topAlbums": tc.albums})
			topSongs := data["topSongs"].([]map[string]interface{})
			topAlbums := data["topAlbums"].([]map[string]interface{})
			if len(topSongs) != 1 || topSongs[0]["id"] != "song-id" || topSongs[0]["name"] != "Song" {
				t.Fatalf("unexpected top songs: %#v", topSongs)
			}
			if len(topAlbums) != 1 || topAlbums[0]["id"] != "123" ||
				topAlbums[0]["name"] != "Album" || topAlbums[0]["url"] != "https://www.jiosaavn.com/album/album/token" {
				t.Fatalf("unexpected top albums: %#v", topAlbums)
			}
		})
	}
}
