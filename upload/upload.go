package upload

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

func Uploads(filePaths string, objectNames string, contentTypes string) (string, error) {
	endpoint := "115.190.132.202:9000"
	accessKeyID := "minio_liuna"
	secretAccessKey := "minio_liuna"
	useSSL := false

	minioClient, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKeyID, secretAccessKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		log.Fatalln(err)
	}

	filePath := filePaths //上传图片的路径
	bucketName := "2307a.liuna"
	objectName := objectNames //定义一个上传图片的名

	ctx := context.Background()
	exists, errBucketExists := minioClient.BucketExists(ctx, bucketName)
	if errBucketExists != nil {
		log.Fatalln(errBucketExists)
	}
	if !exists {
		err = minioClient.MakeBucket(ctx, bucketName, minio.MakeBucketOptions{})
		if err != nil {
			log.Fatalln(err)
		}
		fmt.Printf("Successfully created %s\n", bucketName)
	}
	contentType := contentTypes //定义一个上传图片的类型
	_, err = minioClient.FPutObject(ctx, bucketName, objectName, filePath, minio.PutObjectOptions{ContentType: contentType})
	//_, err = minioClient.FPutObject(ctx, bucketName, objectName, filePath, minio.PutObjectOptions{})
	if err != nil {
		log.Fatalln(err)
	}

	presignedURL, err := minioClient.PresignedGetObject(ctx, bucketName, objectName, time.Hour*24*7, nil)
	if err != nil {
		log.Fatalln(err)
	}
	fmt.Println(presignedURL)
	//fmt.Printf("Successfully uploaded %s to %s/%s\n", filePath, bucketName, objectName)
	return fmt.Sprintf("Successfully uploaded %s to %s/%s\n", filePath, objectName, contentType), err
}
