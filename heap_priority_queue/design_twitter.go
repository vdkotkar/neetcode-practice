package main

import (
	"container/heap"
	"fmt"
)

/*
Design a simplified version of Twitter where users can post tweets, follow/unfollow another user, and is able to see the 10 most recent tweets in the user's news feed.

Implement the Twitter class:

Twitter() Initializes your twitter object.
void postTweet(int userId, int tweetId) Composes a new tweet with ID tweetId by the user userId. Each call to this function will be made with a unique tweetId.
List<Integer> getNewsFeed(int userId) Retrieves the 10 most recent tweet IDs in the user's news feed. Each item in the news feed must be posted by users who the user followed or by the user themself. Tweets must be ordered from most recent to least recent.
void follow(int followerId, int followeeId) The user with ID followerId started following the user with ID followeeId.
void unfollow(int followerId, int followeeId) The user with ID followerId started unfollowing the user with ID followeeId.

Example 1:

Input
["Twitter", "postTweet", "getNewsFeed", "follow", "postTweet", "getNewsFeed", "unfollow", "getNewsFeed"]
[[], [1, 5], [1], [1, 2], [2, 6], [1], [1, 2], [1]]
Output
[null, null, [5], null, null, [6, 5], null, [5]]

Explanation
Twitter twitter = new Twitter();
twitter.postTweet(1, 5); // User 1 posts a new tweet (id = 5).
twitter.getNewsFeed(1);  // User 1's news feed should return a list with 1 tweet id -> [5]. return [5]
twitter.follow(1, 2);    // User 1 follows user 2.
twitter.postTweet(2, 6); // User 2 posts a new tweet (id = 6).
twitter.getNewsFeed(1);  // User 1's news feed should return a list with 2 tweet ids -> [6, 5]. Tweet id 6 should precede tweet id 5 because it is posted after tweet id 5.
twitter.unfollow(1, 2);  // User 1 unfollows user 2.
twitter.getNewsFeed(1);  // User 1's news feed should return a list with 1 tweet id -> [5], since user 1 is no longer following user 2.
*/

type Tweet struct {
	id        int
	timestamp int
}

// FeedItem represents a tweet in the max-heap along with pointers
// to fetch the next older tweet from the same user.
type FeedItem struct {
	tweet  Tweet
	userId int
	index  int
}

type MaxHeap []FeedItem

func (h MaxHeap) Len() int           { return len(h) }
func (h MaxHeap) Less(i, j int) bool { return h[i].tweet.timestamp > h[j].tweet.timestamp }
func (h MaxHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *MaxHeap) Push(x any) {
	*h = append(*h, x.(FeedItem))
}

func (h *MaxHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

type Twitter struct {
	timestamp int
	tweets    map[int][]Tweet
	following map[int]map[int]bool
}

func Constructor() Twitter {
	return Twitter{
		timestamp: 0,
		tweets:    make(map[int][]Tweet),
		following: make(map[int]map[int]bool),
	}
}

func (this *Twitter) PostTweet(userId int, tweetId int) {
	this.timestamp++
	this.tweets[userId] = append(this.tweets[userId], Tweet{
		id:        tweetId,
		timestamp: this.timestamp,
	})
}

func (this *Twitter) GetNewsFeed(userId int) []int {
	h := &MaxHeap{}
	heap.Init(h)

	// Helper to push a user's single most recent tweet onto the heap
	addLatestTweet := func(uid int) {
		userTweets := this.tweets[uid]
		if len(userTweets) > 0 {
			lastIdx := len(userTweets) - 1
			heap.Push(h, FeedItem{
				tweet:  userTweets[lastIdx],
				userId: uid,
				index:  lastIdx,
			})
		}
	}

	// 1. Add the user's own latest tweet
	addLatestTweet(userId)

	// 2. Add the latest tweet from each followee
	for followeeId := range this.following[userId] {
		if followeeId != userId { // Avoid duplicates if user somehow followed themselves
			addLatestTweet(followeeId)
		}
	}

	// 3. Extract up to 10 most recent tweets
	feed := make([]int, 0, 10)
	for h.Len() > 0 && len(feed) < 10 {
		top := heap.Pop(h).(FeedItem)
		feed = append(feed, top.tweet.id)

		// If this user has older tweets, push the next most recent one
		if top.index > 0 {
			nextIdx := top.index - 1
			heap.Push(h, FeedItem{
				tweet:  this.tweets[top.userId][nextIdx],
				userId: top.userId,
				index:  nextIdx,
			})
		}
	}

	return feed
}

func (this *Twitter) Follow(followerId int, followeeId int) {
	if followerId == followeeId {
		return
	}
	if this.following[followerId] == nil {
		this.following[followerId] = make(map[int]bool)
	}
	this.following[followerId][followeeId] = true
}

func (this *Twitter) Unfollow(followerId int, followeeId int) {
	if this.following[followerId] != nil {
		delete(this.following[followerId], followeeId)
	}
}

func main() {
	twitter := Constructor()

	// 1. User 1 posts tweet 5
	twitter.PostTweet(1, 5)
	fmt.Println("Feed for User 1:", twitter.GetNewsFeed(1)) // Expected: [5]

	// 2. User 1 follows User 2
	twitter.Follow(1, 2)

	// 3. User 2 posts tweet 6
	twitter.PostTweet(2, 6)
	fmt.Println("Feed for User 1 after following User 2:", twitter.GetNewsFeed(1)) // Expected: [6, 5]

	// 4. User 1 unfollows User 2
	twitter.Unfollow(1, 2)
	fmt.Println("Feed for User 1 after unfollowing User 2:", twitter.GetNewsFeed(1)) // Expected: [5]

	// 5. Additional check: More than 10 tweets limit
	for i := 100; i < 115; i++ {
		twitter.PostTweet(1, i)
	}
	fmt.Println("Feed for User 1 (capped at 10):", twitter.GetNewsFeed(1)) // Expected: [114 113 112 111 110 109 108 107 106 105]
}

