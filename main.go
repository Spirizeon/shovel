package main

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"slices"
	"time"
	"golang.org/x/net/html"
)

/*
 * seed URL, scrape HTML
 * parse HTML and extract hyperlinks
 * print website title on console
 * push to array, for each goroutine, do the same
 * make it run for x seconds
 */



func main(){
	//specifiy domain url (x.com) | duration | routines
	var seedURL string = os.Args[1]
	duration, err := strconv.Atoi(os.Args[2])
	if err != nil {
		panic(err)
	}
	routines, err:= strconv.Atoi(os.Args[3])
	if err != nil {
		panic(err)
	}
	Client := &http.Client{}
	channel := make(chan string,100)
	urlstorage := make([]string,1000)
	channel <- seedURL
	//crawler function
	for i:=0;i<=routines;i++{
		go func(){
			// if channel is not empty
			// download html
			// parse href
			// pump href into channel
			// pump title into console

			//connection logic ---------_>
			var nextseed string =<-channel
			resp, err:= Client.Get(nextseed)
			if err!= nil{
				fmt.Println("error encountered")
				panic(err)
			}



			// parsing logic -----------_>
			z := html.NewTokenizer(resp.Body)
			depth := 0
			for {
				tt := z.Next()
				switch tt {
					case html.ErrorToken:
						continue
					case html.TextToken:
						if depth > 0{
							continue
						}
					case html.StartTagToken:
						tn := z.Token()
						if tn.Data == "a"{
							for _,a := range tn.Attr {
								if a.Key == "href" {
									if strings.Contains(a.Val, "http") {
										//pump into channel
										if !slices.Contains(urlstorage,a.Val){
											fmt.Println(a.Val)
											urlstorage = append(urlstorage,a.Val)
											channel <- a.Val
										}
									}
								}
							}
						}
					}
				}
		}()
	}
	time.Sleep(time.Second * time.Duration(duration))
	close(channel)
}
