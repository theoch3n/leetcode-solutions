package Intersection_Of_Two_Arrays

/* Description
#Easy

#Array #Hash Table #Two Pointers #Binary Search #Sorting

Given two integer arrays nums1 and nums2, return an array of their intersection. Each element in the result must be unique and you may return the result in any order.

Example 1:
	- Input: nums1 = [1,2,2,1], nums2 = [2,2]
	- Output: [2]

Example 2:
	- Input: nums1 = [4,9,5], nums2 = [9,4,9,8,4]
	- Output: [9,4]
	- Explanation: [4,9] is also accepted.


Constraints:
	- 1 <= nums1.length, nums2.length <= 1000
	- 0 <= nums1[i], nums2[i] <= 1000
*/
func intersection(nums1 []int, nums2 []int) []int {
	count1 := make([]int, 1001)
	count2 := make([]int, 1001)
	result := make([]int, 0)

	for _, value := range nums1 {
		count1[value] = 1
	}
	for _, value := range nums2 {
		count2[value] = 1
	}

	for i := 0; i <= 1000; i++ {
		if count1[i]+count2[i] == 2 {
			result = append(result, i)
		}
	}

	return result
}
