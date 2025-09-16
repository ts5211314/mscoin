from PIL import Image
from transformers import BlipProcessor, BlipForConditionalGeneration
from translate import Translator

def image_to_english_scene(image_path, model_local_path=None):
    """
    输入图片路径，输出中英文场景描述
    :param model_local_path: 本地模型路径（后续有更好的大模型就用这个）
    :return: 英文场景描述和中文描述
    """
    model_name = "Salesforce/blip-image-captioning-base"
    
    # 加载模型和处理器
    if model_local_path:
        processor = BlipProcessor.from_pretrained(model_local_path)
        model = BlipForConditionalGeneration.from_pretrained(model_local_path)
    else:
        processor = BlipProcessor.from_pretrained(model_name)
        model = BlipForConditionalGeneration.from_pretrained(model_name)
    
    # 读取图片
    try:
        image = Image.open(image_path).convert("RGB")
    except Exception as e:
        return f"Error loading image: {str(e)}"
    
   
    inputs = processor(image, return_tensors="pt")
    out = model.generate(**inputs, max_length=50, num_beams=5)
    english_desc = processor.decode(out[0], skip_special_tokens=True)
    return english_desc

#转化为中文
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

if __name__ == "__main__":
    IMAGE_PATH = "image.png"  # 替换为你的图片路径
    LOCAL_MODEL_PATH = None   # 本地模型路径
    
    # 1. 生成英文场景描述
    english_result = image_to_english_scene(IMAGE_PATH, LOCAL_MODEL_PATH)
    print("英文场景描述:", english_result)
    
    # 2. 翻译为中文
    chinese_result = translate_to_chinese(english_result)
    print("中文场景描述:", chinese_result)
