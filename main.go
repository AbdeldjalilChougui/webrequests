package main

import ("net/http";"fmt"; "io"; "strings"; "net/url")

func main () {
	PerformGetRequest("https://afiri.in/api/v1/")
	PerformPostRequest("https://afiri.in/post/")
	PerformPostFormRequest("https://afiri.in/postform/")
}


func PerformGetRequest (url string) {
	fmt.Println("Performing GET request to", url)

	response, err := http.Get(url)
	
	if err != nil {
		panic(err)
	}

	defer response.Body.Close()
	content, _ := io.ReadAll(response.Body)
	fmt.Println(string(content))

	var responseString strings.Builder
	byteCount, _ := responseString.Write(content)
	fmt.Println("Byte count is :", byteCount)
	fmt.Println(responseString.String())
}


func PerformPostRequest (url string) {
	fmt.Println("Performing Post request to", url)

	responseBody := strings.NewReader(`
		{
			"course": "Python",
			"duration": "30 days",
			"price": 1000.0
		}
	`)

	response, err := http.Post(url, "application/json", responseBody)
	
	if err != nil {
		panic(err)
	}

	defer response.Body.Close()
	content, _ := io.ReadAll(response.Body)
	fmt.Println(string(content))

	var responseString strings.Builder
	byteCount, _ := responseString.Write(content)
	fmt.Println("Byte count is :", byteCount)
	fmt.Println(responseString.String())
}


func PerformPostFormRequest (myurl string) {
	fmt.Println("Performing Post request to", myurl)

	data := url.Values{}

	data.Add("first_name", "Boomer")
	data.Add("last_name", "Sy")
	data.Add("mission", "DD")
	data.Add("goal", "22")

	response, err := http.PostForm(myurl, data)
	
	if err != nil {
		panic(err)
	}

	defer response.Body.Close()
	content, _ := io.ReadAll(response.Body)
	fmt.Println(string(content))

	var responseString strings.Builder
	byteCount, _ := responseString.Write(content)
	fmt.Println("Byte count is :", byteCount)
	fmt.Println(responseString.String())
}