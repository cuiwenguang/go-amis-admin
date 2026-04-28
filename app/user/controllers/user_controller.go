package controllers

import (
	"net/http"
	"strconv"

	"github.com/cuiwenguang/go-amis-admin/app/user/models"
	"github.com/cuiwenguang/go-amis-admin/database"
	"github.com/gin-gonic/gin"
)

type UserListResponse struct {
	Status int           `json:"status"`
	Msg    string        `json:"msg"`
	Data   []models.User `json:"data"`
	Total  int64         `json:"total"`
}

type UserResponse struct {
	Status int         `json:"status"`
	Msg    string      `json:"msg"`
	Data   models.User `json:"data"`
}

type CommonResponse struct {
	Status int    `json:"status"`
	Msg    string `json:"msg"`
}

func GetUserList(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("perPage", "10"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize

	var users []models.User
	var total int64

	database.DB.Model(&models.User{}).Count(&total)
	result := database.DB.Offset(offset).Limit(pageSize).Find(&users)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, CommonResponse{
			Status: 1,
			Msg:    "获取用户列表失败: " + result.Error.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, UserListResponse{
		Status: 0,
		Msg:    "success",
		Data:   users,
		Total:  total,
	})
}

func GetUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, CommonResponse{
			Status: 1,
			Msg:    "无效的用户ID",
		})
		return
	}

	var user models.User
	result := database.DB.First(&user, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, CommonResponse{
			Status: 1,
			Msg:    "用户不存在",
		})
		return
	}

	c.JSON(http.StatusOK, UserResponse{
		Status: 0,
		Msg:    "success",
		Data:   user,
	})
}

func CreateUser(c *gin.Context) {
	var user models.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, CommonResponse{
			Status: 1,
			Msg:    "请求参数错误: " + err.Error(),
		})
		return
	}

	result := database.DB.Create(&user)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, CommonResponse{
			Status: 1,
			Msg:    "创建用户失败: " + result.Error.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, UserResponse{
		Status: 0,
		Msg:    "创建成功",
		Data:   user,
	})
}

func UpdateUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, CommonResponse{
			Status: 1,
			Msg:    "无效的用户ID",
		})
		return
	}

	var user models.User
	result := database.DB.First(&user, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, CommonResponse{
			Status: 1,
			Msg:    "用户不存在",
		})
		return
	}

	var updateData map[string]interface{}
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, CommonResponse{
			Status: 1,
			Msg:    "请求参数错误: " + err.Error(),
		})
		return
	}

	result = database.DB.Model(&user).Updates(updateData)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, CommonResponse{
			Status: 1,
			Msg:    "更新用户失败: " + result.Error.Error(),
		})
		return
	}

	database.DB.First(&user, id)

	c.JSON(http.StatusOK, UserResponse{
		Status: 0,
		Msg:    "更新成功",
		Data:   user,
	})
}

func DeleteUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, CommonResponse{
			Status: 1,
			Msg:    "无效的用户ID",
		})
		return
	}

	var user models.User
	result := database.DB.First(&user, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, CommonResponse{
			Status: 1,
			Msg:    "用户不存在",
		})
		return
	}

	result = database.DB.Delete(&user)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, CommonResponse{
			Status: 1,
			Msg:    "删除用户失败: " + result.Error.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, CommonResponse{
		Status: 0,
		Msg:    "删除成功",
	})
}
