package middlewares

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"time"

	"send_email_go_rest/lib/crypto"

	"github.com/gin-gonic/gin"
)

func SignatureMiddleware(signingKey, encryptionKey []byte, maxSkew time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		signature := c.GetHeader("X-Signature")
		tsHeader := c.GetHeader("X-Timestamp")
		if signature == "" || tsHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		ts, err := strconv.ParseInt(tsHeader, 10, 64)
		if err != nil || time.Since(time.Unix(ts, 0)).Abs() > maxSkew {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		bodyBytes, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
			return
		}
		c.Request.Body.Close()

		// verifikasi signature dulu, sebelum mencoba dekripsi apa pun
		signedPayload := append(bodyBytes, []byte(tsHeader)...)
		if !crypto.Verify(signingKey, signedPayload, signature) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		var envelope struct {
			Data string `json:"data"`
		}
		if err := json.Unmarshal(bodyBytes, &envelope); err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
			return
		}

		plaintext, err := crypto.DecryptAESGCM(encryptionKey, envelope.Data)
		if err != nil {
			// pesan generik — jangan bocorkan alasan detail (padding/tag mismatch dsb)
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
			return
		}

		c.Request.Body = io.NopCloser(bytes.NewReader(plaintext))
		c.Request.ContentLength = int64(len(plaintext))
		c.Next()
	}
}
