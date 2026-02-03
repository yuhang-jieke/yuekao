package pkg

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

func Upload(address string) error {
	endpoint := "115.190.57.118:9000"
	accessKeyID := "minioadmin"
	secretAccessKey := "minioadmin"
	useSSL := false

	// Initialize minio client object.
	minioClient, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKeyID, secretAccessKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		log.Fatalln(err)
	}

	log.Printf("%#v\n", minioClient) // minioClient is now setup
	file, err := os.Open(address)
	if err != nil {
		fmt.Println(err)
		return nil
	}
	defer file.Close()

	fileStat, err := file.Stat()
	if err != nil {
		fmt.Println(err)
		return nil
	}
	myobject := time.Now().Format("2006--1-02-15-04-05") + ".png"
	uploadInfo, err := minioClient.PutObject(context.Background(), "yuhang", myobject, file, fileStat.Size(), minio.PutObjectOptions{ContentType: "image/png"})
	if err != nil {
		fmt.Println(err)
		return nil
	}
	fmt.Println("Successfully uploaded bytes: ", uploadInfo)
	return err
}
