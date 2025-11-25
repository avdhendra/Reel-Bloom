"use client";

import { useEffect, useRef, useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { zodResolver } from "@hookform/resolvers/zod";

import {
  Card,
  CardHeader,
  CardTitle,
  CardDescription,
  CardContent,
} from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from "@/components/ui/form";
import { Input } from "@/components/ui/input";

import { X } from "lucide-react";
import { api } from "@/modules/utils/utils";

const MAX_FILE_SIZE = 50 * 1024 * 1024;

// Zod schema: only video for now
const videoUploadSchema = z.object({
  video: z
    .instanceof(File, { message: "Please select a video file." })
    .refine((file) => file.size <= MAX_FILE_SIZE, "Video must be under 50MB.")
    .refine(
      (file) => file.type.startsWith("video/"),
      "Only video files are allowed."
    ),
});

type VideoUploadValues = z.infer<typeof videoUploadSchema>;

// Match Go response JSON (`json:"key" "put_url" "mime" "expire_in_seconds"`)
type PresignUploadResponse = {
  success: string;
  data: {
    key: string;
    put_url: string;
    mime: string;
    expire_in_seconds: number;
  };
};

const UploadVideoPage = () => {
  const [previewUrl, setPreviewUrl] = useState<string | null>(null);
  const [isSubmitting, setIsSubmitting] = useState(false);

  const fileInputRef = useRef<HTMLInputElement | null>(null);

  const form = useForm<VideoUploadValues>({
    resolver: zodResolver(videoUploadSchema),
  });

  useEffect(() => {
    return () => {
      if (previewUrl) URL.revokeObjectURL(previewUrl);
    };
  }, [previewUrl]);

  async function onSubmit(values: VideoUploadValues) {
    const file = values.video;

    try {
      setIsSubmitting(true);

      // 1️⃣ Derive extension + title from the file
      const fileName = file.name;
      const dotIndex = fileName.lastIndexOf(".");
      const ext = dotIndex !== -1 ? fileName.slice(dotIndex).toLowerCase() : "";

      // Your backend only supports .mp4, .mov, .webm
      if (![".mp4", ".mov", ".webm"].includes(ext)) {
        throw new Error("Unsupported file extension. Use .mp4, .mov or .webm");
      }

      // Simple title: filename without extension
      const title = dotIndex !== -1 ? fileName.slice(0, dotIndex) : fileName;

      // 2️⃣ Ask backend for presigned PUT URL
      const presignRes = await api.post<PresignUploadResponse>(
        "reel/upload-url",
        {
          ext, // ".mp4" | ".mov" | ".webm"
          title, // optional, backend doesn't require it but it's useful
        }
      );
      console.log("presing", presignRes);

      const { data, success } = presignRes.data;
      //console.log("Key", key, put_url, mime);
      const {key,put_url,mime}=data

      // 3️⃣ Upload the file directly to S3 using the presigned URL
      const putResponse = await fetch(put_url, {
        method: "PUT",
        body: file,
        headers: {
          "Content-Type": mime,
           "x-amz-acl": "private",
        },
      });

      if (!putResponse.ok) {
        throw new Error("Failed to upload video to S3");
      }
      await api.post("/reel", {
        title,
        key,
      });

      console.log("Upload successful. S3 key:", key);

      // Reset form + preview
      setPreviewUrl(null);
      form.reset();
      if (fileInputRef.current) {
        fileInputRef.current.value = "";
      }

      // TODO: show success toast or redirect
    } catch (err) {
      console.error("Upload error:", err);
      // TODO: show error toast
    } finally {
      setIsSubmitting(false);
    }
  }

  // Remove video when clicking X icon
  const handleRemoveVideo = () => {
    setPreviewUrl(null);
    form.resetField("video");

    if (fileInputRef.current) {
      fileInputRef.current.value = "";
    }
  };

  return (
    <Card className="w-full max-w-xl">
      <CardHeader>
        <CardTitle>Upload a Video</CardTitle>
        <CardDescription>Preview your video before uploading.</CardDescription>
      </CardHeader>

      <CardContent>
        <Form {...form}>
          <form
            onSubmit={form.handleSubmit(onSubmit)}
            className="space-y-6"
            noValidate
          >
            {/* Video Input */}
            <FormField
              control={form.control}
              name="video"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Video file</FormLabel>
                  <FormControl>
                    <Input
                      ref={fileInputRef}
                      type="file"
                      accept="video/*"
                      onChange={(e) => {
                        const file = e.target.files?.[0];
                        if (!file) {
                          field.onChange(undefined);
                          setPreviewUrl(null);
                          return;
                        }

                        field.onChange(file);

                        const url = URL.createObjectURL(file);
                        setPreviewUrl((prev) => {
                          if (prev) URL.revokeObjectURL(prev);
                          return url;
                        });
                      }}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            {/* Preview with Remove Icon */}
            {previewUrl && (
              <div className="relative mt-2">
                <button
                  type="button"
                  onClick={handleRemoveVideo}
                  className="
                    absolute -top-2 -right-2 bg-red-600 
                    text-white rounded-full p-1 shadow-md
                    hover:bg-red-700 transition
                  "
                >
                  <X className="h-4 w-4" />
                </button>

                <video
                  src={previewUrl}
                  controls
                  className="w-full rounded-md border"
                />
              </div>
            )}

            <Button type="submit" className="w-full" disabled={isSubmitting}>
              {isSubmitting ? "Uploading..." : "Upload Video"}
            </Button>
          </form>
        </Form>
      </CardContent>
    </Card>
  );
};

export default UploadVideoPage;
