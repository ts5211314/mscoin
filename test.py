import cv2
import time
import threading
from PIL import Image
import torch
from transformers import BlipProcessor, BlipForConditionalGeneration
import os
from translate import Translator

# 1. 创建保存照片的目录
if not os.path.exists("captured_images"):
    os.makedirs("captured_images")

# 2. 加载BLIP模型
model_path = "./blip-model"  # 你的本地模型路径 这个用别的模型也可以 后续你有更好的模型
processor = BlipProcessor.from_pretrained(model_path)
model = BlipForConditionalGeneration.from_pretrained(model_path)

# 3. 设备配置 适用于cpu和cuda
device = "cuda" if torch.cuda.is_available() else "cpu"
model.to(device)



def translate_to_chinese(english_text):
    """
    输入英文文本，输出中文翻译
    :param english_text: 英文场景描述
    :return: 中文翻译结果
    """
    try:
        translator = Translator(to_lang="zh")
        translation = translator.translate(english_text)
        return translation
    except Exception as e:
        return f"翻译失败: {str(e)}"

def generate_en_caption(image):
    """生成英文描述"""
    image_rgb = Image.fromarray(cv2.cvtColor(image, cv2.COLOR_BGR2RGB))
    inputs = processor([image_rgb], return_tensors="pt").to(device)
    out = model.generate(
        **inputs,
        max_length=60,
        num_beams=5,
        repetition_penalty=1.2
    )
    en_caption = processor.decode(out[0], skip_special_tokens=True)
    return en_caption

def display_thread_func(frame, stop_flag):
    """图像显示线程"""
    window_name = "Camera (Press 'q' to exit)"
    cv2.namedWindow(window_name)
    
    while not stop_flag[0]:
        cv2.imshow(window_name, frame)
        if cv2.waitKey(1) & 0xFF == ord('q'):
            stop_flag[0] = True
        time.sleep(0.01)
    
    cv2.destroyWindow(window_name)

def main():
    cap = cv2.VideoCapture(0) #这个0代表的自带摄像头 1为外接的第一个摄像头 也可以用之前的test.mp4 这种视频流处理 ，还可以用网络摄像头RTSP
    if not cap.isOpened():
        print("无法打开摄像头！请检查是否被占用")
        return
    
    try:
        count = 0
        print("开始捕获图像（每5秒1张），按 'q' 键退出...\n")
        stop_flag = [False]
        display_thread = None
        
        while not stop_flag[0]:
            ret, frame = cap.read()
            if not ret:
                print("无法获取图像帧，跳过本次")
                time.sleep(1)
                continue
            
            # 保存图像
            timestamp = time.strftime("%Y%m%d_%H%M%S")
            image_path = f"captured_images/photo_{timestamp}_{count}.jpg"
            cv2.imwrite(image_path, frame)
            print(f"已保存图像：{image_path}")
            
            # 1. 生成英文描述
            en_caption = generate_en_caption(frame)
            print(f"英文描述：{en_caption}")
            
            # 2. 翻译为中文
            cn_caption = translate_to_chinese(en_caption)
            print(f"中文描述：{cn_caption}\n")
            
            # 管理显示线程
            if display_thread and display_thread.is_alive():
                stop_flag[0] = True
                display_thread.join()
                stop_flag[0] = False
            
            display_thread = threading.Thread(
                target=display_thread_func,
                args=(frame.copy(), stop_flag)
            )
            display_thread.daemon = True
            display_thread.start()
            
            count += 1
            # 等待5秒，同时检查退出信号
            start_time = time.time()
            while time.time() - start_time < 5 and not stop_flag[0]:
                time.sleep(0.1)
        
    except KeyboardInterrupt:
        print("程序已手动终止")
    finally:
        stop_flag[0] = True
        if display_thread and display_thread.is_alive():
            display_thread.join()
        cap.release()
        cv2.destroyAllWindows()
        print("资源已释放")

if __name__ == "__main__":
    main()
